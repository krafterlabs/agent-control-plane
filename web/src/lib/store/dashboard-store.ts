import { useSyncExternalStore } from "react";
import { apiGet } from "@/lib/api/client";
import { BACKSTOP_REFETCH_MS, QUOTA_TIMEOUT_MS, QUOTA_REFRESH_MS, REFETCH_DEBOUNCE_MS } from "@/lib/api/constants";
import { prependEventRing } from "@/lib/api/event-buffer";
import { ApiForbiddenError, ApiParseError, ApiUnavailableError } from "@/lib/api/errors";
import { parseGraph } from "@/lib/api/parse-graph";
import { parseState } from "@/lib/api/parse-state";
import { createEventStream } from "@/lib/api/stream";
import type { ConnectionStatus, Graph, State, WatchEvent } from "@/lib/api/types";

export type DashboardSnapshot = {
  state: State | null;
  graph: Graph | null;
  events: WatchEvent[];
  connection: ConnectionStatus;
  error: Error | null;
  droppedParseRecords: number;
};

export type DashboardStore = {
  subscribe: (listener: () => void) => () => void;
  getSnapshot: () => DashboardSnapshot;
  start: () => void;
  stop: () => void;
  retry: () => Promise<void>;
  refreshQuota: (force?: boolean) => Promise<boolean>;
};

type StoreDeps = {
  fetchImpl?: typeof fetch;
  setTimeoutImpl?: typeof setTimeout;
  clearTimeoutImpl?: typeof clearTimeout;
  now?: () => number;
};

const RELEVANT_EVENT_KINDS = new Set(["state", "new", "quota", "stalled", "activity", "done"]);

export function createDashboardStore(deps: StoreDeps = {}): DashboardStore {
  const setTimeoutImpl = deps.setTimeoutImpl ?? setTimeout;
  const clearTimeoutImpl = deps.clearTimeoutImpl ?? clearTimeout;

  let snapshot: DashboardSnapshot = {
    state: null,
    graph: null,
    events: [],
    connection: { kind: "offline" },
    error: null,
    droppedParseRecords: 0,
  };

  const listeners = new Set<() => void>();
  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let backstopTimer: ReturnType<typeof setTimeout> | null = null;
  let quotaTimer: ReturnType<typeof setTimeout> | null = null;
  let stream: { abort: () => void } | null = null;
  let started = false;
  let pullGeneration = 0;

  const emit = () => {
    for (const listener of listeners) {
      listener();
    }
  };

  const setSnapshot = (patch: Partial<DashboardSnapshot>) => {
    snapshot = { ...snapshot, ...patch };
    emit();
  };

  const clearDebounce = () => {
    if (debounceTimer !== null) {
      clearTimeoutImpl(debounceTimer);
      debounceTimer = null;
    }
  };

  const pullAll = async (reason: "refetch" | "backstop" | "reconnect") => {
    const gen = ++pullGeneration;
    try {
      const [stateRaw, graphRaw] = await Promise.all([
        apiGet("/api/state", { fetchImpl: deps.fetchImpl }),
        apiGet("/api/graph", { fetchImpl: deps.fetchImpl }),
      ]);
      if (gen !== pullGeneration) {
        return;
      }
      const stateParsed = parseState(stateRaw);
      const graphParsed = parseGraph(graphRaw);
      setSnapshot({
        state: stateParsed.state ?? snapshot.state,
        graph: graphParsed.graph ?? snapshot.graph,
        error: stateParsed.state && graphParsed.graph ? null : new ApiParseError(),
        droppedParseRecords: stateParsed.droppedRecords + graphParsed.droppedRecords,
      });
      if (reason === "reconnect") {
        setSnapshot({ connection: { kind: "live" } });
      }
    } catch (err) {
      if (gen !== pullGeneration) {
        return;
      }
      if (err instanceof ApiForbiddenError || err instanceof ApiUnavailableError || err instanceof ApiParseError) {
        setSnapshot({ error: err });
      } else {
        setSnapshot({ error: new ApiUnavailableError() });
      }
    }
  };

  const refreshQuota = async (force = false): Promise<boolean> => {
    try {
      await apiGet(force ? "/api/quota/refresh" : "/api/quota", {
        fetchImpl: deps.fetchImpl,
        method: "POST",
        timeoutMs: QUOTA_TIMEOUT_MS,
      });
    } catch {
      return false;
    }
    await pullAll("refetch");
    return true;
  };

  let quotaPolling = false;

  const pollQuota = async () => {
    if (quotaPolling) return;
    quotaPolling = true;
    await refreshQuota();
    quotaPolling = false;
  };

  const startQuota = () => {
    void pollQuota();
    quotaTimer = setTimeoutImpl(() => {
      quotaTimer = null;
      if (started) startQuota();
    }, QUOTA_REFRESH_MS);
  };

  const scheduleRefetch = () => {
    if (debounceTimer !== null) {
      return;
    }
    debounceTimer = setTimeoutImpl(() => {
      debounceTimer = null;
      void pullAll("refetch");
    }, REFETCH_DEBOUNCE_MS);
  };

  const onStreamEvent = (event: WatchEvent) => {
    if (RELEVANT_EVENT_KINDS.has(event.kind)) {
      scheduleRefetch();
    }
    setSnapshot({ events: prependEventRing(snapshot.events, event) });
  };

  const startBackstop = () => {
    if (backstopTimer !== null) {
      clearTimeoutImpl(backstopTimer);
    }
    backstopTimer = setTimeoutImpl(() => {
      backstopTimer = null;
      void pullAll("backstop");
      startBackstop();
    }, BACKSTOP_REFETCH_MS);
  };

  const start = () => {
    if (started) {
      return;
    }
    started = true;
    void pullAll("refetch");
    startBackstop();
    startQuota();
    stream = createEventStream(
      {
        onStatus: (connection) => setSnapshot({ connection }),
        onEvent: onStreamEvent,
        onReconnect: () => {
          void pullAll("reconnect");
        },
      },
      {
        fetchImpl: deps.fetchImpl,
        setTimeoutImpl,
        clearTimeoutImpl,
        now: deps.now,
        knownTicketIds: () => snapshot.state?.tickets.map((t) => t.id) ?? [],
      },
    );
  };

  const stop = () => {
    started = false;
    clearDebounce();
    if (backstopTimer !== null) {
      clearTimeoutImpl(backstopTimer);
      backstopTimer = null;
    }
    if (quotaTimer !== null) {
      clearTimeoutImpl(quotaTimer);
      quotaTimer = null;
    }
    stream?.abort();
    stream = null;
  };

  return {
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    getSnapshot() {
      return snapshot;
    },
    start,
    stop,
    retry: () => pullAll("refetch"),
    refreshQuota,
  };
}

let defaultStore: DashboardStore | null = null;

export function getDashboardStore(): DashboardStore {
  if (!defaultStore) {
    defaultStore = createDashboardStore();
  }
  return defaultStore;
}

export function useDashboardStore(): DashboardSnapshot {
  const store = getDashboardStore();
  return useSyncExternalStore(store.subscribe, store.getSnapshot, store.getSnapshot);
}
