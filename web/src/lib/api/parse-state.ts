import { asBoolean, asNumber, asString, isRecord } from "./guards";
import { parseTicket } from "./parse-ticket";
import { buildSummary } from "./summary";
import type { AdvisorSnapshot, AgentSession, ParseBatch, PowerStatus, QuotaRow, State, StateCounts, TerminalSession } from "./types";

function parseCounts(raw: unknown): StateCounts | null {
  if (!isRecord(raw)) {
    return null;
  }
  const out: StateCounts = {};
  for (const [key, value] of Object.entries(raw)) {
    const n = asNumber(value);
    if (n === null) {
      return null;
    }
    out[key] = n;
  }
  return out;
}

function parseQuotaRow(raw: unknown): QuotaRow | null {
  if (!isRecord(raw)) {
    return null;
  }
  const provider = asString(raw.provider);
  const pool = asString(raw.pool);
  const percent = asNumber(raw.percent);
  const recorded_at = asString(raw.recorded_at);
  const expires_at = asString(raw.expires_at);
  if (provider === null || pool === null || percent === null || recorded_at === null || expires_at === null) {
    return null;
  }
  const ceiling = asNumber(raw.ceiling_pct);
  return { provider, pool, percent, recorded_at, expires_at, ...(ceiling === null ? {} : { ceiling_pct: ceiling }) };
}

function parseTerminal(raw: unknown): TerminalSession | null {
  if (!isRecord(raw)) {
    return null;
  }
  const locator = asString(raw.locator);
  const attempt = asString(raw.attempt);
  const alive = asBoolean(raw.alive);
  if (locator === null || attempt === null || alive === null) {
    return null;
  }
  return { locator, attempt, alive };
}

function parseAdvisor(raw: unknown): AdvisorSnapshot | null {
  if (!isRecord(raw)) {
    return null;
  }
  const state = asString(raw.state);
  if (state === null) {
    return null;
  }
  return { state };
}

function parseTickets(raw: unknown): ParseBatch<State["tickets"][number]> {
  if (!Array.isArray(raw)) {
    return { items: [], dropped: 0 };
  }
  const items: State["tickets"] = [];
  let dropped = 0;
  for (const row of raw) {
    const ticket = parseTicket(row);
    if (ticket === null) {
      dropped += 1;
      continue;
    }
    items.push(ticket);
  }
  return { items, dropped };
}

function parseQuota(raw: unknown): ParseBatch<QuotaRow> {
  if (!Array.isArray(raw)) {
    return { items: [], dropped: 0 };
  }
  const items: QuotaRow[] = [];
  let dropped = 0;
  for (const row of raw) {
    const quota = parseQuotaRow(row);
    if (quota === null) {
      dropped += 1;
      continue;
    }
    items.push(quota);
  }
  return { items, dropped };
}

function parseTerminals(raw: unknown): ParseBatch<TerminalSession> {
  if (!Array.isArray(raw)) {
    return { items: [], dropped: 0 };
  }
  const items: TerminalSession[] = [];
  let dropped = 0;
  for (const row of raw) {
    const session = parseTerminal(row);
    if (session === null) {
      dropped += 1;
      continue;
    }
    items.push(session);
  }
  return { items, dropped };
}

const AGENT_STATES: AgentSession["state"][] = ["working", "idle", "waiting_input", "unknown"];

function parseAgents(raw: unknown): AgentSession[] | undefined {
  if (!Array.isArray(raw)) return undefined;
  return raw.flatMap((row) => {
    if (!isRecord(row)) return [];
    const provider = asString(row.provider);
    if (provider === null) return [];
    const state = AGENT_STATES.find((s) => s === row.state) ?? "unknown";
    const folder = asString(row.folder);
    const tool = asString(row.tool);
    const since = asString(row.since);
    return [{ provider, state, ...(folder ? { folder } : {}), ...(tool ? { tool } : {}), ...(since ? { since } : {}) }];
  });
}

export type StateParseResult = {
  state: State | null;
  droppedRecords: number;
};

function parsePower(raw: unknown): PowerStatus | undefined {
  if (!isRecord(raw)) return undefined;
  const on_battery = asBoolean(raw.on_battery);
  const warn = asBoolean(raw.warn);
  const keep_awake = asString(raw.keep_awake);
  const detail = asString(raw.detail);
  if (on_battery === null || warn === null || keep_awake === null || detail === null) return undefined;
  return { on_battery, warn, keep_awake, detail };
}

export function parseState(raw: unknown): StateParseResult {
  if (!isRecord(raw)) {
    return { state: null, droppedRecords: 0 };
  }
  const schema = asNumber(raw.schema);
  const ruleset_generation = asString(raw.ruleset_generation);
  const host = asString(raw.host);
  const degraded = asString(raw.degraded);
  const counts = parseCounts(raw.counts);
  const running_agents = asNumber(raw.running_agents);
  const advisor = parseAdvisor(raw.advisor);
  if (
    schema === null ||
    ruleset_generation === null ||
    host === null ||
    degraded === null ||
    counts === null ||
    running_agents === null ||
    advisor === null
  ) {
    return { state: null, droppedRecords: 0 };
  }
  const tickets = parseTickets(raw.tickets);
  const quota = parseQuota(raw.quota);
  const terminals = parseTerminals(raw.terminals);
  const droppedRecords = tickets.dropped + quota.dropped + terminals.dropped;
  const power = parsePower(raw.power);
  const agents = parseAgents(raw.agents);
  return {
    state: {
      schema,
      ruleset_generation,
      host,
      degraded,
      tickets: tickets.items,
      counts,
      quota: quota.items,
      running_agents,
      terminals: terminals.items,
      advisor,
      summary: buildSummary(counts),
      ...(power ? { power } : {}),
      ...(agents ? { agents } : {}),
      ...(tickets.dropped > 0 ? { unreadTickets: tickets.dropped } : {}),
      ...(raw.queue_paused === true ? { queuePaused: true } : {}),
    },
    droppedRecords,
  };
}