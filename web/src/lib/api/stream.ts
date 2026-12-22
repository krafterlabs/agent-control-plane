import { STREAM_RECONNECT_CAP_MS, STREAM_RECONNECT_INITIAL_MS, STREAM_SEEN_LIMIT } from "./constants";
import { watchEventContentHash } from "./parse-event";
import { feedSseBuffer } from "./stream-parse";
import type { ConnectionStatus, WatchEvent } from "./types";

export type EventStreamHandlers = {
  onStatus: (status: ConnectionStatus) => void;
  onEvent: (event: WatchEvent) => void;
  onReconnect?: () => void;
};

export type EventStreamDeps = {
  fetchImpl?: typeof fetch;
  setTimeoutImpl?: typeof setTimeout;
  clearTimeoutImpl?: typeof clearTimeout;
  now?: () => number;
  knownTicketIds?: () => Iterable<string>;
};

export type EventStreamController = {
  abort: () => void;
};

type StreamInternal = {
  seenHashes: Set<string>;
  seenNewTickets: Set<string>;
  reconnectMs: number;
  retryTimer: ReturnType<typeof setTimeout> | null;
  activeAbort: AbortController | null;
};

export function createEventStream(
  handlers: EventStreamHandlers,
  deps: EventStreamDeps = {},
): EventStreamController {
  const fetchImpl = deps.fetchImpl ?? fetch;
  const setTimeoutImpl = deps.setTimeoutImpl ?? setTimeout;
  const clearTimeoutImpl = deps.clearTimeoutImpl ?? clearTimeout;
  const now = deps.now ?? (() => Date.now());
  const internal: StreamInternal = {
    seenHashes: new Set(),
    seenNewTickets: new Set(),
    reconnectMs: STREAM_RECONNECT_INITIAL_MS,
    retryTimer: null,
    activeAbort: null,
  };
  let stopped = false;

  const clearRetry = () => {
    if (internal.retryTimer !== null) {
      clearTimeoutImpl(internal.retryTimer);
      internal.retryTimer = null;
    }
  };

  const scheduleReconnect = (offline: boolean) => {
    if (stopped) {
      return;
    }
    clearRetry();
    const delay = internal.reconnectMs;
    const nextRetryAt = now() + delay;
    handlers.onStatus(
      offline ? { kind: "offline" } : { kind: "reconnecting", nextRetryAt },
    );
    internal.retryTimer = setTimeoutImpl(() => {
      internal.retryTimer = null;
      void loop();
    }, delay);
    internal.reconnectMs = Math.min(internal.reconnectMs * 2, STREAM_RECONNECT_CAP_MS);
  };

  const handleEvent = (event: WatchEvent, knownTicketIds: Set<string>) => {
    internal.reconnectMs = STREAM_RECONNECT_INITIAL_MS;
    if (!acceptReplayEvent(internal.seenHashes, internal.seenNewTickets, event, knownTicketIds)) {
      return;
    }
    handlers.onStatus({ kind: "live" });
    handlers.onEvent(event);
  };

  const pump = async (reader: ReadableStreamDefaultReader<Uint8Array>, knownTicketIds: Set<string>) => {
    const decoder = new TextDecoder();
    let buffer = "";
    for (;;) {
      const { done, value } = await reader.read();
      if (done) {
        return;
      }
      const fed = feedSseBuffer(buffer, decoder.decode(value, { stream: true }));
      buffer = fed.buffer;
      for (const event of fed.events) {
        handleEvent(event, knownTicketIds);
      }
    }
  };

  const knownIds = (): Set<string> => {
    const out = new Set<string>();
    if (deps.knownTicketIds) {
      for (const id of deps.knownTicketIds()) {
        out.add(id);
      }
    }
    return out;
  };

  let openedOnce = false;

  const loop = async () => {
    if (stopped) {
      return;
    }
    clearRetry();
    const knownTicketIds = knownIds();
    const reopen = openedOnce;
    openedOnce = true;
    internal.activeAbort?.abort();
    const abort = new AbortController();
    internal.activeAbort = abort;
    try {
      const response = await fetchImpl("/api/events", {
        signal: abort.signal,
      });
      if (!response.ok || !response.body) {
        throw new Error("stream failed");
      }
      handlers.onStatus({ kind: "live" });
      if (reopen) {
        handlers.onReconnect?.();
      }
      await pump(response.body.getReader(), knownTicketIds);
      scheduleReconnect(false);
    } catch (err) {
      if (stopped || (err instanceof DOMException && err.name === "AbortError")) {
        return;
      }
      scheduleReconnect(true);
    }
  };

  void loop();

  return {
    abort: () => {
      stopped = true;
      clearRetry();
      internal.activeAbort?.abort();
      internal.activeAbort = null;
    },
  };
}

function remember(seen: Set<string>, key: string) {
  seen.add(key);
  if (seen.size > STREAM_SEEN_LIMIT) {
    seen.delete(seen.values().next().value as string);
  }
}

export function acceptReplayEvent(
  internalSeen: Set<string>,
  seenNew: Set<string>,
  event: WatchEvent,
  knownTicketIds: Set<string>,
): boolean {
  if (event.kind === "done") {
    return false;
  }
  const hash = watchEventContentHash(event);
  if (internalSeen.has(hash)) {
    return false;
  }
  if (event.kind === "new") {
    const nid = event.ticket || event.name;
    if (nid && (seenNew.has(nid) || knownTicketIds.has(nid))) {
      return false;
    }
    if (nid) {
      remember(seenNew, nid);
    }
  }
  remember(internalSeen, hash);
  return true;
}
