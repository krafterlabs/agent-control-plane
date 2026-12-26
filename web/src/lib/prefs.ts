import { DEFAULT_VIEW, type ViewState } from "@/lib/domain/view";

export const PREFS_KEY = "acp.prefs.v1";

export type Route = "inbox" | "pipeline" | "ledger" | "usage" | "settings";
const ROUTES: Route[] = ["inbox", "pipeline", "ledger", "usage", "settings"];

export type Prefs = {
  view: ViewState;
  sidebarCollapsed: boolean;
  foldedGroups: string[];
  notify: boolean;
  shortcuts: boolean;
};

export const DEFAULT_PREFS: Prefs = { view: DEFAULT_VIEW, sidebarCollapsed: false, foldedGroups: ["done"], notify: true, shortcuts: true };

const TABS = ["all", "needs", "blocked", "running", "queued", "paused", "done"];
const SORTS = ["attention", "id", "provider", "role", "started"];
const GROUPS = ["state", "provider", "goal", "none"];

export function sanitize(raw: unknown): Prefs {
  if (typeof raw !== "object" || raw === null) return DEFAULT_PREFS;
  const r = raw as Record<string, unknown>;
  const v = (typeof r.view === "object" && r.view !== null ? r.view : {}) as Record<string, unknown>;
  const pick = <T extends string>(value: unknown, allowed: string[], fallback: T): T =>
    typeof value === "string" && allowed.includes(value) ? (value as T) : fallback;
  return {
    view: {
      tab: pick(v.tab, TABS, DEFAULT_VIEW.tab),
      provider: typeof v.provider === "string" ? v.provider : null,
      sort: pick(v.sort, SORTS, DEFAULT_VIEW.sort),
      dir: pick(v.dir, ["asc", "desc"], DEFAULT_VIEW.dir),
      group: pick(v.group, GROUPS, DEFAULT_VIEW.group),
      query: typeof v.query === "string" ? v.query.slice(0, 80) : "",
    },
    sidebarCollapsed: r.sidebarCollapsed === true,
    notify: r.notify !== false,
    shortcuts: r.shortcuts !== false,
    foldedGroups: Array.isArray(r.foldedGroups) ? r.foldedGroups.filter((g): g is string => typeof g === "string") : DEFAULT_PREFS.foldedGroups,
  };
}

export function loadPrefs(storage: Pick<Storage, "getItem"> = window.localStorage): Prefs {
  try {
    const text = storage.getItem(PREFS_KEY);
    return text ? sanitize(JSON.parse(text)) : DEFAULT_PREFS;
  } catch {
    return DEFAULT_PREFS;
  }
}

export function savePrefs(prefs: Prefs, storage: Pick<Storage, "setItem"> = window.localStorage): void {
  try {
    storage.setItem(PREFS_KEY, JSON.stringify(prefs));
  } catch {
    return;
  }
}

export function parseRoute(hash: string): Route {
  const name = hash.replace(/^#\/?/, "");
  return (ROUTES as string[]).includes(name) ? (name as Route) : "inbox";
}
