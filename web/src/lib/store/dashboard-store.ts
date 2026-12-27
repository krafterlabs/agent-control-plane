import { useSyncExternalStore } from "react";
import { apiGet } from "@/lib/api/client";
import { BACKSTOP_REFETCH_MS, QUOTA_TIMEOUT_MS, QUOTA_REFRESH_MS, REFETCH_DEBOUNCE_MS } from "@/lib/api/constants";
import { prependEventRing } from "@/lib/api/event-buffer";
import { ApiForbiddenError, ApiParseError, ApiUnavailableError } from "@/lib/api/errors";
import { parseState } from "@/lib/api/parse-state";
import { createEventStream } from "@/lib/api/stream";
import type { ConnectionStatus, State, WatchEvent } from "@/lib/api/types";

export type DashboardSnapshot = {
  state: State | null;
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

const URGENT_EVENT_KINDS = new Set(["state", "new"]);

const isHidden = () => typeof document !== "undefined" && document.visibilityState === "hidden";

export function createDashboardStore(deps: StoreDeps = {}): DashboardStore {
  const setTimeoutImpl = deps.setTimeoutImpl ?? setTimeout;
  const clearTimeoutImpl = deps.clearTimeoutImpl ?? clearTimeout;

  let snapshot: DashboardSnapshot = {
    state: null,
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
  let stateGeneration = 0;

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

  const pull = async (reconnect = false) => {
    const generation = ++stateGeneration;
    try {
      const parsed = parseState(await apiGet("/api/state", { fetchImpl: deps.fetchImpl }));
      if (generation !== stateGeneration) {
        return;
      }
      setSnapshot({
        ...(parsed.state ? { state: parsed.state } : {}),
        error: parsed.state ? null : new ApiParseError(),
        droppedParseRecords: parsed.droppedRecords,
      });
      if (reconnect) {
        setSnapshot({ connection: { kind: "live" } });
      }
    } catch (err) {
      if (generation !== stateGeneration) {
        return;
      }
      if (err instanceof ApiForbiddenError || err instanceof ApiUnavailableError || err instanceof ApiParseError) {
        setSnapshot({ error: err });
      } else {
        setSnapshot({ error: new ApiUnavailableError() });
      }
    }
  };

  const readQuota = async (force: boolean): Promise<boolean> => {
    try {
      await apiGet(force ? "/api/quota/refresh" : "/api/quota", {
        fetchImpl: deps.fetchImpl,
        method: "POST",
        timeoutMs: QUOTA_TIMEOUT_MS,
      });
    } catch {
      return false;
    }
    return true;
  };

  const refreshQuota = async (force = false): Promise<boolean> => {
    const ok = await readQuota(force);
    if (ok) await pull();
    return ok;
  };

  let quotaPolling = false;

  const pollQuota = async () => {
    if (quotaPolling || isHidden()) return;
    quotaPolling = true;
    await readQuota(false);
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
      void pull();
    }, REFETCH_DEBOUNCE_MS);
  };

  const onStreamEvent = (event: WatchEvent) => {
    if (URGENT_EVENT_KINDS.has(event.kind) || !isHidden() || event.to === "waiting_input" || event.from === "waiting_input") {
      scheduleRefetch();
    }
    setSnapshot({ events: prependEventRing(snapshot.events, event) });
  };

  const onVisibility = () => {
    if (!isHidden()) void pull();
  };

  const startBackstop = () => {
    if (backstopTimer !== null) {
      clearTimeoutImpl(backstopTimer);
    }
    backstopTimer = setTimeoutImpl(() => {
      backstopTimer = null;
      if (!isHidden()) void pull();
      startBackstop();
    }, BACKSTOP_REFETCH_MS);
  };

  const start = () => {
    if (started) {
      return;
    }
    started = true;
    void pull();
    document.addEventListener("visibilitychange", onVisibility);
    startBackstop();
    startQuota();
    stream = createEventStream(
      {
        onStatus: (connection) => setSnapshot({ connection }),
        onEvent: onStreamEvent,
        onReconnect: () => {
          void pull(true);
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
    document.removeEventListener("visibilitychange", onVisibility);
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
    retry: () => pull(),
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
