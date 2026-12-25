import { asBoolean, asNumber, asString, asStringArray, isRecord } from "./guards";
import type { Ticket, TicketActivity, TicketScope, TicketState } from "./types";

const TICKET_STATES: TicketState[] = [
  "queued",
  "reserved",
  "running",
  "reported",
  "closed",
  "blocked",
  "uncertain",
  "failed",
  "dropped",
  "stale",
];

function parseActivity(raw: unknown): TicketActivity | null {
  if (!isRecord(raw)) {
    return null;
  }
  const state = asString(raw.state);
  const heuristic = asBoolean(raw.heuristic);
  if (state === null || heuristic === null) {
    return null;
  }
  const source = asString(raw.source) ?? undefined;
  const since = asString(raw.since) ?? undefined;
  return { state, heuristic, source, since };
}

function parseScope(raw: unknown): TicketScope | null {
  if (raw === "read-only" || raw === "unbounded") {
    return raw;
  }
  return asStringArray(raw);
}

function parseState(raw: unknown): TicketState | null {
  const s = asString(raw);
  if (s === null) {
    return null;
  }
  return TICKET_STATES.includes(s as TicketState) ? (s as TicketState) : null;
}

function parseUsage(tokens: unknown, cost: unknown): Pick<Ticket, "tokens" | "cost"> {
  if (!isRecord(tokens)) return {};
  const total = ["input", "output", "cache_write", "cache_read"].reduce((sum, key) => sum + (asNumber(tokens[key]) ?? 0), 0);
  return { tokens: total, cost: asNumber(cost) };
}

export function parseTicket(raw: unknown): Ticket | null {
  if (!isRecord(raw)) {
    return null;
  }
  const id = asString(raw.id);
  const name = asString(raw.name);
  const role = asString(raw.role);
  const state = parseState(raw.state);
  const reason = asString(raw.reason);
  const owner = asString(raw.owner);
  const provider = asString(raw.provider);
  const profile = asString(raw.profile);
  const scope = parseScope(raw.scope);
  const generation = asNumber(raw.generation);
  const attempt = asString(raw.attempt);
  const deps = asStringArray(raw.deps);
  const startedAt = asString(raw.started_at);
  const endedAt = asString(raw.ended_at);
  const review = asString(raw.review);
  const goal = asString(raw.goal);
  if (
    id === null ||
    name === null ||
    role === null ||
    state === null ||
    reason === null ||
    owner === null ||
    provider === null ||
    profile === null ||
    scope === null ||
    generation === null ||
    attempt === null ||
    deps === null
  ) {
    return null;
  }
  let activity: TicketActivity | undefined;
  if (raw.activity !== undefined) {
    const parsed = parseActivity(raw.activity);
    if (parsed === null) {
      return null;
    }
    activity = parsed;
  }
  return {
    id,
    name,
    role,
    state,
    reason,
    owner,
    provider,
    profile,
    scope,
    deps,
    generation,
    attempt,
    activity,
    ...(startedAt === null ? {} : { started_at: startedAt }),
    ...(endedAt === null ? {} : { ended_at: endedAt }),
    ...(review === null ? {} : { review }),
    ...(goal === null ? {} : { goal }),
    ...(raw.held === true ? { held: true } : {}),
    ...parseUsage(raw.tokens, raw.cost),
    ...(typeof raw.position === "number" ? { position: raw.position } : {}),
    ...(typeof raw.priority === "string" ? { priority: raw.priority } : {}),
  };
}