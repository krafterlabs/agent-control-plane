import { STEP_STATES, type Step, type StepState } from "./steps";

export type SortKey = "attention" | "id" | "provider" | "role" | "started";
export type SortDir = "asc" | "desc";
export type GroupBy = "state" | "provider" | "goal" | "none";

export type ViewState = {
  tab: StepState | "all";
  provider: string | null;
  sort: SortKey;
  dir: SortDir;
  group: GroupBy;
  query: string;
};

export const DEFAULT_VIEW: ViewState = {
  tab: "all",
  provider: null,
  sort: "attention",
  dir: "asc",
  group: "state",
  query: "",
};

export const SORT_LABELS: Record<SortKey, string> = {
  attention: "Attention",
  id: "Ticket id",
  provider: "Provider",
  role: "Role",
  started: "Started",
};

export const GROUP_LABELS: Record<GroupBy, string> = {
  state: "State",
  provider: "Provider",
  goal: "Goal",
  none: "None",
};

const ATTENTION: Record<StepState, number> = { needs: 0, blocked: 1, running: 2, queued: 3, paused: 4, done: 5 };

export const GROUP_TITLES: Record<StepState, string> = {
  needs: "Needs you",
  blocked: "Blocked",
  running: "Running",
  queued: "Queued",
  paused: "Paused",
  done: "Done",
};

export function isFiltered(view: ViewState): boolean {
  return view.tab !== "all" || view.provider !== null || view.query.trim() !== "";
}

export function isDefaultView(view: ViewState): boolean {
  return (
    !isFiltered(view) &&
    view.sort === DEFAULT_VIEW.sort &&
    view.dir === DEFAULT_VIEW.dir &&
    view.group === DEFAULT_VIEW.group
  );
}

export function matches(step: Step, view: ViewState): boolean {
  if (view.tab !== "all" && step.state !== view.tab) return false;
  if (view.provider !== null && step.provider !== view.provider) return false;
  const q = view.query.trim().toLowerCase();
  return q === "" || step.id.toLowerCase().includes(q) || step.name.toLowerCase().includes(q);
}

function compare(a: Step, b: Step, key: SortKey): number {
  switch (key) {
    case "attention":
      return ATTENTION[a.state] - ATTENTION[b.state];
    case "id":
      return a.id.localeCompare(b.id);
    case "provider":
      return a.provider.localeCompare(b.provider) || a.id.localeCompare(b.id);
    case "role":
      return a.role.localeCompare(b.role) || a.id.localeCompare(b.id);
    case "started": {
      if (a.startedAt === null && b.startedAt === null) return 0;
      if (a.startedAt === null) return 1;
      if (b.startedAt === null) return -1;
      return a.startedAt - b.startedAt;
    }
  }
}

export function sortSteps(steps: Step[], view: Pick<ViewState, "sort" | "dir">): Step[] {
  const sign = view.dir === "asc" ? 1 : -1;
  return [...steps].sort((a, b) => {
    const base = compare(a, b, view.sort);
    if (base !== 0) return sign * base;
    return a.id.localeCompare(b.id);
  });
}

export type Group = { key: string; title: string; state: StepState | null; steps: Step[] };

export function groupSteps(steps: Step[], by: GroupBy): Group[] {
  if (by === "none") return [{ key: "all", title: "All tickets", state: null, steps }];
  if (by === "provider") {
    const map = new Map<string, Step[]>();
    for (const s of steps) map.set(s.provider, [...(map.get(s.provider) ?? []), s]);
    return [...map.entries()]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([provider, list]) => ({ key: provider, title: provider || "No provider", state: null, steps: list }));
  }
  if (by === "goal") {
    const goals = [...new Set(steps.map((s) => s.goal ?? ""))].sort((a, b) => Number(a === "") - Number(b === "") || a.localeCompare(b));
    return goals.map((goal) => {
      const list = steps.filter((s) => (s.goal ?? "") === goal);
      return { key: `goal:${goal}`, title: `${goal || "No goal"} (${list.filter((s) => s.state === "done").length} of ${list.length} done)`, state: null, steps: list };
    });
  }
  return STEP_STATES.map((state) => ({
    key: state,
    title: GROUP_TITLES[state],
    state,
    steps: steps.filter((s) => s.state === state),
  })).filter((g) => g.steps.length > 0);
}

export function layoutView(steps: Step[], view: ViewState): Group[] {
  return groupSteps(sortSteps(steps.filter((s) => matches(s, view)), view), view.group);
}

export function pinLayout(frozen: Group[] | null, fresh: Group[]): Group[] {
  if (frozen === null) return fresh;
  const byId = new Map(fresh.flatMap((g) => g.steps.map((s) => [s.id, s] as const)));
  const placed = new Set<string>();
  const kept = new Map(
    frozen.map((g) => {
      const steps = g.steps.flatMap((was) => {
        const now = byId.get(was.id);
        if (!now || (now.state !== was.state && (now.state === "needs" || now.state === "blocked"))) return [];
        placed.add(was.id);
        return [now];
      });
      return [g.key, { ...g, steps }];
    }),
  );
  const order = [...frozen.map((g) => g.key)];
  fresh.forEach((g, at) => {
    const target = kept.get(g.key) ?? { ...g, steps: [] };
    if (!kept.has(g.key)) {
      const before = fresh.slice(0, at).reverse().find((p) => order.includes(p.key));
      order.splice(before ? order.indexOf(before.key) + 1 : 0, 0, g.key);
      kept.set(g.key, target);
    }
    target.title = g.title;
    let after = -1;
    for (const step of g.steps) {
      const found = target.steps.findIndex((s) => s.id === step.id);
      if (found !== -1) after = found;
      else if (!placed.has(step.id)) target.steps.splice(++after, 0, step);
    }
  });
  return order.map((key) => kept.get(key)!).filter((g) => g.steps.length > 0);
}
