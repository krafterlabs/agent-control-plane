import type { Graph, State, StateSummary, Ticket, WatchEvent } from "@/lib/api/types";

const DONE_STATES = new Set(["closed", "dropped", "stale", "failed"]);

const ATTENTION_ORDER: Record<string, number> = {
  reported: 0,
  blocked: 1,
  uncertain: 1,
  failed: 1,
  running: 2,
  queued: 3,
  reserved: 3,
  closed: 4,
  dropped: 4,
  stale: 4,
};

export type QueueRow = {
  position: number;
  ticket: Ticket;
};

export function selectSummary(state: State | null): StateSummary {
  if (!state) {
    return { running: 0, waitingOnYou: 0, queued: 0, blocked: 0 };
  }
  return state.summary;
}

export function selectAgentsByAttention(state: State | null): Ticket[] {
  if (!state) {
    return [];
  }
  return [...state.tickets].sort((a, b) => {
    const ar = ATTENTION_ORDER[a.state] ?? 5;
    const br = ATTENTION_ORDER[b.state] ?? 5;
    if (ar !== br) {
      return ar - br;
    }
    return a.name.localeCompare(b.name);
  });
}

export function selectQuotaByProvider(state: State | null): Record<string, Record<string, number>> {
  const out: Record<string, Record<string, number>> = {};
  if (!state) {
    return out;
  }
  for (const row of state.quota) {
    const pools = out[row.provider] ?? {};
    pools[row.pool] = row.percent;
    out[row.provider] = pools;
  }
  return out;
}

export function selectQueue(state: State | null): QueueRow[] {
  if (!state) {
    return [];
  }
  const queued = state.tickets.filter((t) => t.state === "queued" || t.state === "reserved");
  return queued.map((ticket, index) => ({
    position: index + 1,
    ticket,
  }));
}

export function selectEventsByKind(events: WatchEvent[], kind: string): WatchEvent[] {
  if (kind === "all") {
    return events;
  }
  return events.filter((ev) => ev.kind === kind);
}

export function selectGraph(state: State | null, graph: Graph | null): Graph | null {
  return graph;
}

export function ticketIsDone(ticket: Ticket): boolean {
  return DONE_STATES.has(ticket.state);
}