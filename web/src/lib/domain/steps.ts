import type { Graph, GraphNode, State, Ticket, WatchEvent } from "@/lib/api/types";

export type StepState = "needs" | "blocked" | "running" | "queued" | "paused" | "done";

export const STEP_STATES: StepState[] = ["needs", "blocked", "running", "queued", "paused", "done"];

export const STATE_WORD: Record<StepState, string> = {
  needs: "Needs you",
  blocked: "Blocked",
  running: "Running",
  queued: "Waiting",
  paused: "Paused",
  done: "Done",
};

const ACP_TO_STEP: Record<string, StepState> = {
  reported: "needs",
  blocked: "blocked",
  uncertain: "blocked",
  failed: "blocked",
  running: "running",
  queued: "queued",
  reserved: "queued",
  closed: "done",
  dropped: "done",
  stale: "done",
};

const LIVE = new Set(["running", "reserved"]);

export function isAsking({ acpState, activity }: Pick<Step, "acpState" | "activity">): boolean {
  return LIVE.has(acpState) && activity?.state === "waiting_input";
}

export function needsAttention(step: Pick<Step, "state" | "acpState">): boolean {
  return step.state === "needs" || (step.state === "blocked" && step.acpState !== "failed");
}

export function activityWords(state: string, tool?: string, guess = false): string {
  if (state === "waiting_input") {
    if (guess) return tool ? `asking? (${tool})` : "asking?";
    return tool ? `asks to use ${tool}` : "asking for permission";
  }
  return state === "unknown" ? "no activity yet" : state;
}

export function stepStateOf(acpState: string, held = false, activity?: Ticket["activity"]): StepState {
  if (isAsking({ acpState, activity })) return "needs";
  const state = ACP_TO_STEP[acpState] ?? "queued";
  return held && acpState === "queued" ? "paused" : state;
}

export type Step = {
  id: string;
  name: string;
  role: string;
  state: StepState;
  acpState: string;
  reason: string;
  providerKey: string;
  provider: string;
  deps: string[];
  dependents: string[];
  activity: Ticket["activity"];
  scope: Ticket["scope"];
  owner: string;
  attempt: string;
  review?: string;
  profile: string;
  startedAt: number | null;
  endedAt: number | null;
  goal?: string;
  position?: number;
  priority?: string;
  tokens?: number;
  cost?: number | null;
};

export function stepLabel(step: Pick<Step, "id" | "name">): string {
  return step.name || step.id;
}

export function labelOf(steps: Step[], id: string): string {
  const step = steps.find((s) => s.id === id);
  return step ? stepLabel(step) : id;
}

export function providerFamily(providerKey: string): string {
  const head = providerKey.split("-")[0];
  return head && head.length > 0 ? head : providerKey;
}

function toMs(iso: string | undefined): number | null {
  if (!iso) return null;
  const t = Date.parse(iso);
  return Number.isNaN(t) ? null : t;
}

type Seen = { startedAt: number | null; endedAt: number | null };

export function seenFromEvents(events: WatchEvent[]): Map<string, Seen> {
  const out = new Map<string, Seen>();
  const chronological = [...events].sort((a, b) => Date.parse(a.time) - Date.parse(b.time));
  for (const ev of chronological) {
    if (ev.kind !== "state" && ev.kind !== "new") continue;
    const at = toMs(ev.time);
    if (at === null) continue;
    const cur = out.get(ev.ticket) ?? { startedAt: null, endedAt: null };
    if (ev.to === "running" && cur.startedAt === null) cur.startedAt = at;
    if (stepStateOf(ev.to) === "done") cur.endedAt = at;
    out.set(ev.ticket, cur);
  }
  return out;
}

export function buildSteps(state: State | null, graph: Graph | null, events: WatchEvent[], graphAt: number = Date.now()): Step[] {
  if (!state) return [];
  const nodes = new Map<string, GraphNode>((graph?.nodes ?? []).map((n) => [n.id, n]));
  const seen = seenFromEvents(events);
  const dependents = new Map<string, string[]>();
  for (const t of state.tickets) {
    for (const dep of t.deps) {
      dependents.set(dep, [...(dependents.get(dep) ?? []), t.id]);
    }
  }
  return state.tickets.map((t) => {
    const node = nodes.get(t.id);
    const fromEvents = seen.get(t.id);
    const sinceReserved = node?.elapsed_ns ? Math.round(node.elapsed_ns / 1e6) : null;
    const step = stepStateOf(t.state, t.held, t.activity);
    const ownStart = toMs(t.started_at);
    const ownEnd = toMs(t.ended_at);
    const waiting = step === "queued" || step === "paused";
    const startedAt = waiting ? null : ownStart ?? (sinceReserved !== null ? graphAt - sinceReserved : (fromEvents?.startedAt ?? null));
    const endedAt = step === "done" ? (ownEnd ?? fromEvents?.endedAt ?? null) : null;
    return {
      id: t.id,
      name: t.name,
      role: t.role,
      state: step,
      acpState: t.state,
      reason: t.reason,
      providerKey: t.provider,
      provider: providerFamily(t.provider),
      deps: t.deps,
      dependents: dependents.get(t.id) ?? [],
      activity: t.activity,
      scope: t.scope,
      owner: t.owner,
      attempt: t.attempt,
      review: t.review,
      goal: t.goal,
      position: t.position,
      priority: t.priority,
      tokens: t.tokens,
      cost: t.cost,
      profile: t.profile,
      startedAt,
      endedAt,
    };
  });
}

export function elapsedMs(step: Step, now: number): number | null {
  if (step.startedAt === null || step.state === "queued") return null;
  if (step.state !== "done") return now - step.startedAt;
  return step.endedAt !== null ? step.endedAt - step.startedAt : null;
}

export function pendingDeps(step: Step, all: Step[]): string[] {
  const byId = new Map(all.map((s) => [s.id, s]));
  return step.deps.filter((d) => {
    const dep = byId.get(d);
    return dep !== undefined && dep.state !== "done";
  });
}

export function queueOf(steps: Step[]): Step[] {
  const place = (s: Step) => s.position ?? Number.MAX_SAFE_INTEGER;
  return steps.filter((s) => s.state === "queued" || s.state === "paused").sort((a, b) => place(a) - place(b));
}

export function namedReason(reason: string, all: Step[]): string {
  return reason.replace(/\b[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}\b(?: \(([^)]+)\))?/g, (id, name: string | undefined) => name ?? labelOf(all, id));
}

export function waitText(step: Step, all: Step[]): string {
  if (step.state === "paused") return "Paused";
  const waits = pendingDeps(step, all);
  if (waits.length > 0) return `Waits for ${waits.map((w) => labelOf(all, w)).join(", ")}`;
  return namedReason(step.reason, all) || "Ready to launch";
}

export function costText({ tokens, cost }: Pick<Step, "tokens" | "cost">): string {
  if (tokens === undefined) return "--";
  if (cost !== undefined && cost !== null) return `~${cost.toFixed(2)}`;
  if (tokens >= 1_000_000) return `${(tokens / 1_000_000).toFixed(1)}M tok`;
  return tokens >= 1_000 ? `${(tokens / 1_000).toFixed(1)}k tok` : `${tokens} tok`;
}

export function countByState(steps: Step[]): Record<StepState, number> {
  const out: Record<StepState, number> = { needs: 0, blocked: 0, running: 0, queued: 0, paused: 0, done: 0 };
  for (const s of steps) out[s.state] += 1;
  return out;
}
