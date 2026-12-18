import { API_HEADER_TOKEN, STREAM_RECONNECT_CAP_MS, STREAM_RECONNECT_INITIAL_MS } from "./constants";
import { parseWatchEvent, watchEventContentHash } from "./parse-event";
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
  token: string,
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

  const shouldSkipEvent = (event: WatchEvent, knownTicketIds: Set<string>): boolean => {
    if (event.kind === "done") {
      return true;
    }
    const hash = watchEventContentHash(event);
    if (internal.seenHashes.has(hash)) {
      return true;
    }
    if (event.kind === "new") {
      const nid = event.ticket || event.name;
      if (nid && (internal.seenNewTickets.has(nid) || knownTicketIds.has(nid))) {
        return true;
      }
      if (nid) {
        internal.seenNewTickets.add(nid);
      }
    }
    internal.seenHashes.add(hash);
    return false;
  };

  const handleEvent = (event: WatchEvent, knownTicketIds: Set<string>) => {
    internal.reconnectMs = STREAM_RECONNECT_INITIAL_MS;
    if (shouldSkipEvent(event, knownTicketIds)) {
      return;
    }
    handlers.onStatus({ kind: "live" });
    handlers.onEvent(event);
  };

  const pump = async (
    reader: ReadableStreamDefaultReader<Uint8Array>,
    decoder: TextDecoder,
    buf: string,
    knownTicketIds: Set<string>,
  ): Promise<string> => {
    const { done, value } = await reader.read();
    if (done) {
      return buf;
    }
    const chunk = decoder.decode(value, { stream: true });
    const fed = feedSseBuffer(buf, chunk);
    for (const event of fed.events) {
      handleEvent(event, knownTicketIds);
    }
    return pump(reader, decoder, fed.buffer, knownTicketIds);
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
        headers: {
          [API_HEADER_TOKEN]: token,
        },
        signal: abort.signal,
      });
      if (!response.ok || !response.body) {
        throw new Error("stream failed");
      }
      handlers.onStatus({ kind: "live" });
      if (reopen) {
        handlers.onReconnect?.();
      }
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      await pump(reader, decoder, "", knownTicketIds);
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
      seenNew.add(nid);
    }
  }
  internalSeen.add(hash);
  return true;
}

export function parseWatchEventLine(line: string): WatchEvent | null {
  const prefix = "data: ";
  if (!line.startsWith(prefix)) {
    return null;
  }
  try {
    return parseWatchEvent(JSON.parse(line.slice(prefix.length)));
  } catch {
    return null;
  }
}