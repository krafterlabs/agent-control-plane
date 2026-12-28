import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { actionCode, actionsEnabled, runAction, type ActionRequest } from "@/lib/api/actions";
import { apiGet } from "@/lib/api/client";
import { readAppearance } from "@/lib/domain/appearance";
import { configCeilings } from "@/lib/domain/quota";
import type { Density, ThemeMode } from "@/lib/theme/constants";
import { type StepAction, actionsFor } from "@/lib/domain/actions";
import { buildSteps, countByState, needsAttention, type Step } from "@/lib/domain/steps";
import { type Group, type ViewState, layoutView, pinLayout, DEFAULT_VIEW } from "@/lib/domain/view";
import { loadPrefs, parseRoute, savePrefs, type Prefs, type Route } from "@/lib/prefs";
import { useDashboardStore, getDashboardStore, type DashboardSnapshot } from "@/lib/store/dashboard-store";
import { useTheme } from "@/lib/theme/ThemeProvider";
import { agentNotificationText, askingKey, attentionIds, newAttention, notificationText } from "@/lib/notify";
import { STALE_AFTER_MS } from "./constants";
import { NowProvider } from "./useNow";

export type Toast = { id: number; message: string; tone: "info" | "warn" };
export type Pending = { step: Step; action: StepAction } | null;

export type Health = "loading" | "live" | "stale" | "disconnected" | "error";

export type AppValue = {
  snapshot: DashboardSnapshot;
  steps: Step[];
  health: Health;
  lastDataAt: number | null;
  lostAt: number | null;
  counts: ReturnType<typeof countByState>;
  attention: number;
  asking: number;
  ceilings: [string, number][];
  shortcuts: boolean;
  setShortcuts: (on: boolean) => void;
  route: Route;
  go: (route: Route) => void;
  view: ViewState;
  setView: (patch: Partial<ViewState>) => void;
  clearView: () => void;
  groups: Group[];
  visibleIds: string[];
  folded: string[];
  toggleFold: (key: string) => void;
  pinList: (on: boolean) => void;
  selectedId: string | null;
  selected: Step | null;
  select: (id: string | null) => void;
  peek: boolean;
  notify: boolean;
  setNotify: (on: boolean) => void;
  chooseTheme: (theme: ThemeMode) => void;
  chooseDensity: (density: Density) => void;
  sidebarCollapsed: boolean;
  toggleSidebar: () => void;
  drawerOpen: boolean;
  setDrawerOpen: (open: boolean) => void;
  paletteOpen: boolean;
  setPaletteOpen: (open: boolean) => void;
  shortcutsOpen: boolean;
  setShortcutsOpen: (open: boolean) => void;
  toasts: Toast[];
  toast: (message: string, tone?: Toast["tone"]) => void;
  dismissToast: (id: number) => void;
  pending: Pending;
  ask: (step: Step, action: StepAction) => void;
  closePending: () => void;
  actionsFor: (step: Step) => StepAction[];
  canAct: boolean;
  readOnly: boolean;
  busy: boolean;
  act: (request: ActionRequest, done: string) => Promise<boolean>;
  newTicketOpen: boolean;
  setNewTicketOpen: (open: boolean) => void;
};

const Ctx = createContext<AppValue | null>(null);

export function useApp(): AppValue {
  const v = useContext(Ctx);
  if (!v) throw new Error("useApp outside AppProvider");
  return v;
}

function useStale(lastDataAt: number | null): boolean {
  const [staleAt, setStaleAt] = useState<number | null>(null);
  useEffect(() => {
    if (lastDataAt === null) return;
    let id: number | undefined;
    const arm = (from: number) => {
      window.clearTimeout(id);
      setStaleAt(null);
      if (document.visibilityState !== "hidden") id = window.setTimeout(() => setStaleAt(lastDataAt), from + STALE_AFTER_MS + 1 - Date.now());
    };
    const onVisibility = () => arm(Date.now());
    arm(lastDataAt);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      window.clearTimeout(id);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [lastDataAt]);
  return lastDataAt !== null && staleAt === lastDataAt;
}

function isTyping(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  return !!el && (el.tagName === "INPUT" || el.tagName === "TEXTAREA" || el.tagName === "SELECT" || el.isContentEditable);
}

export function AppProvider({ children }: { children: ReactNode }) {
  const snapshot = useDashboardStore();
  const { mode, setMode, setDensity } = useTheme();
  const [prefs, setPrefs] = useState<Prefs>(() => loadPrefs());
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.hash));
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [shortcutsOpen, setShortcutsOpen] = useState(false);
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [pending, setPending] = useState<Pending>(null);
  const [pinned, setPinned] = useState<Group[] | null>(null);
  const [allowed, setAllowed] = useState<boolean | null>(() => (actionCode() === "" ? false : null));
  const canAct = allowed === true;
  const [busy, setBusy] = useState(false);
  const [ceilings, setCeilings] = useState<[string, number][]>([]);
  const [newTicketOpen, setNewTicketOpen] = useState(false);
  const toastId = useRef(0);
  const lastData = useRef<{ at: number | null; ref: unknown }>({ at: null, ref: null });
  const lost = useRef<number | null>(null);
  const opener = useRef<HTMLElement | null>(null);
  const gPending = useRef(0);

  useEffect(() => {
    getDashboardStore().start();
    return () => getDashboardStore().stop();
  }, []);

  useEffect(() => {
    if (actionCode() === "") return;
    void actionsEnabled().then(setAllowed);
  }, []);

  useEffect(() => {
    void apiGet("/api/config").then((config) => {
      setCeilings(configCeilings(config));
      const saved = readAppearance(config);
      if (saved.theme) setMode(saved.theme);
      if (saved.density) setDensity(saved.density);
      if (saved.notify !== undefined) setPrefs((p) => ({ ...p, notify: saved.notify === true }));
    }, () => undefined);
  }, [setMode, setDensity]);

  useEffect(() => savePrefs(prefs), [prefs]);
  useEffect(() => setPinned(null), [prefs.view]);

  useEffect(() => {
    const onHash = () => setRoute(parseRoute(window.location.hash));
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  if (snapshot.state !== lastData.current.ref) lastData.current = { at: Date.now(), ref: snapshot.state };
  const lastDataAt = snapshot.state ? lastData.current.at : null;

  const stale = useStale(lastDataAt);
  const connected = snapshot.connection.kind === "live" && snapshot.error === null;
  if (!connected && snapshot.state && lost.current === null) lost.current = Date.now();
  if (connected) lost.current = null;

  let health: Health = "live";
  if (!snapshot.state) health = snapshot.error ? "error" : "loading";
  else if (!connected) health = "disconnected";
  else if (stale) health = "stale";

  const steps = useMemo(() => buildSteps(snapshot.state, snapshot.events), [snapshot.state, snapshot.events]);
  const counts = useMemo(() => countByState(steps), [steps]);
  const view = prefs.view;
  const fresh = useMemo(() => layoutView(steps, view), [steps, view]);
  const groups = useMemo(() => pinLayout(pinned, fresh), [pinned, fresh]);
  const visibleIds = useMemo(
    () => groups.filter((g) => !prefs.foldedGroups.includes(g.key)).flatMap((g) => g.steps.map((s) => s.id)),
    [groups, prefs.foldedGroups],
  );
  const attentionSteps = steps.filter(needsAttention);
  const asking = (snapshot.state?.agents ?? []).filter((a) => a.state === "waiting_input").length;
  const attention = attentionSteps.length + asking;
  const selected = steps.find((s) => s.id === selectedId) ?? null;

  const [peek, setPeek] = useState(false);
  const selectedRef = useRef<string | null>(null);
  const select = useCallback((id: string | null, keepFocus = false) => {
    const prev = selectedRef.current;
    selectedRef.current = id;
    setPeek(keepFocus);
    if ((prev === null || keepFocus) && id !== null) opener.current = document.activeElement as HTMLElement | null;
    if (prev !== null && id === null) {
      const el = opener.current;
      opener.current = null;
      window.setTimeout(() => {
        if (el && el.isConnected) el.focus();
        else document.getElementById("main")?.focus();
      }, 0);
    }
    setSelectedId(id);
  }, []);

  const go = useCallback((next: Route) => {
    window.location.hash = `#/${next}`;
    setRoute(next);
    setDrawerOpen(false);
  }, []);
  const setView = useCallback((patch: Partial<ViewState>) => setPrefs((p) => ({ ...p, view: { ...p.view, ...patch } })), []);
  const clearView = useCallback(() => setPrefs((p) => ({ ...p, view: { ...DEFAULT_VIEW } })), []);
  const toggleFold = useCallback(
    (key: string) =>
      setPrefs((p) => ({ ...p, foldedGroups: p.foldedGroups.includes(key) ? p.foldedGroups.filter((k) => k !== key) : [...p.foldedGroups, key] })),
    [],
  );
  const toggleSidebar = useCallback(() => setPrefs((p) => ({ ...p, sidebarCollapsed: !p.sidebarCollapsed })), []);
  const pinList = useCallback((on: boolean) => setPinned((p) => (on ? (p ?? fresh) : null)), [fresh]);
  const toast = useCallback((message: string, tone: Toast["tone"] = "info") => {
    const id = ++toastId.current;
    setToasts((t) => [...t.slice(-3), { id, message, tone }]);
    window.setTimeout(() => setToasts((t) => t.filter((x) => x.id !== id)), 6000);
  }, []);
  const dismissToast = useCallback((id: number) => setToasts((t) => t.filter((x) => x.id !== id)), []);

  const act = useCallback(
    async (request: ActionRequest, done: string) => {
      setBusy(true);
      try {
        const { queued } = await runAction(request);
        toast(queued ? `${done}. It is queued.` : done);
        void getDashboardStore().retry();
        return true;
      } catch (error) {
        toast(error instanceof Error ? error.message : "The action failed.", "warn");
        return false;
      } finally {
        setBusy(false);
      }
    },
    [toast],
  );
  const keep = useCallback(
    (name: string, value: string | boolean) => {
      if (canAct) void act({ action: "setting", key: `dashboard::${name}`, value: JSON.stringify(value) }, `Saved ${name}`);
    },
    [canAct, act],
  );
  const chooseTheme = useCallback((theme: ThemeMode) => { setMode(theme); keep("theme", theme); }, [setMode, keep]);
  const chooseDensity = useCallback((density: Density) => { setDensity(density); keep("density", density); }, [setDensity, keep]);
  const stepActions = useCallback((step: Step) => actionsFor(step, canAct), [canAct]);

  const ref = useRef({ visibleIds, selectedId, mode, route, shortcuts: prefs.shortcuts });
  ref.current = { visibleIds, selectedId, mode, route, shortcuts: prefs.shortcuts };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen(true);
        return;
      }
      if (e.metaKey || e.ctrlKey || e.altKey || isTyping(e.target)) return;
      if (document.querySelector('[role="dialog"],[role="alertdialog"],[role="menu"]')) return;
      const k = e.key;
      if (!ref.current.shortcuts && k !== "Escape") return;
      if (gPending.current && Date.now() - gPending.current < 1200) {
        gPending.current = 0;
        const map: Record<string, Route> = { i: "inbox", p: "pipeline", l: "ledger", u: "usage", s: "settings" };
        const target = map[k];
        if (target) {
          e.preventDefault();
          go(target);
          return;
        }
      }
      if (k === "/") { e.preventDefault(); setPaletteOpen(true); }
      else if (k === "?") { e.preventDefault(); setShortcutsOpen(true); }
      else if (k === "[") toggleSidebar();
      else if (k === "t") chooseTheme(ref.current.mode === "dark" ? "light" : "dark");
      else if (k === "g") gPending.current = Date.now();
      else if (k === "Escape") { select(null); setDrawerOpen(false); }
      else if ((k === "j" || k === "k") && ref.current.route === "inbox") {
        const ids = ref.current.visibleIds;
        if (ids.length === 0) return;
        const i = ids.indexOf(ref.current.selectedId ?? "");
        const next = k === "j" ? Math.min(ids.length - 1, i + 1) : Math.max(0, i === -1 ? 0 : i - 1);
        const id = ids[next]!;
        document.querySelector<HTMLElement>(`[data-row="${CSS.escape(id)}"] button.id`)?.focus();
        select(id, true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [go, select, chooseTheme, toggleSidebar]);

  const seenAttention = useRef<string[] | null>(null);
  const seenAsking = useRef<Set<string> | null>(null);
  useEffect(() => {
    if (!snapshot.state) return;
    const waiting = (snapshot.state.agents ?? []).filter((a) => a.state === "waiting_input");
    const newAsking = seenAsking.current === null ? [] : waiting.filter((a) => !seenAsking.current!.has(askingKey(a)));
    seenAsking.current = new Set(waiting.map(askingKey));
    const fresh = newAttention(seenAttention.current, steps);
    seenAttention.current = attentionIds(steps);
    const notices = [
      ...fresh.map((s) => ({ ...notificationText(s), tag: `acp-${s.id}-${s.state}` })),
      ...newAsking.map((a) => ({ ...agentNotificationText(a), tag: `acp-${askingKey(a)}` })),
    ];
    if (!prefs.notify || notices.length === 0 || typeof Notification === "undefined" || Notification.permission !== "granted") return;
    for (const { title, body, tag } of notices.slice(0, 3)) {
      try {
        new Notification(title, { body, tag });
      } catch {
        toast("This browser could not show a notification.", "warn");
        break;
      }
    }
    if (notices.length > 3) toast(`${notices.length - 3} more need attention. Open the inbox.`, "warn");
  }, [steps, snapshot.state, prefs.notify, toast]);

  const setNotify = useCallback(
    (on: boolean) => {
      setPrefs((p) => ({ ...p, notify: on }));
      keep("notify", on);
      if (!on) return;
      if (typeof Notification === "undefined") {
        toast("This browser cannot show notifications.", "warn");
        return;
      }
      if (Notification.permission === "default") {
        void Notification.requestPermission().then((r) => {
          if (r !== "granted") toast("Notifications are blocked. Allow them in the browser's site settings.", "warn");
        });
      } else if (Notification.permission === "denied") {
        toast("Notifications are blocked. Allow them in the browser's site settings.", "warn");
      }
    },
    [toast, keep],
  );

  useEffect(() => {
    document.title = attention > 0 ? `(${attention}) ACP` : "ACP";
  }, [attention]);

  const value: AppValue = {
    snapshot, steps, health, lastDataAt, lostAt: lost.current, counts, attention, asking, ceilings,
    shortcuts: prefs.shortcuts, setShortcuts: (on) => setPrefs((p) => ({ ...p, shortcuts: on })), route, go, view, setView, clearView, groups, visibleIds,
    folded: prefs.foldedGroups, toggleFold, pinList, selectedId, selected, select, peek,
    notify: prefs.notify, setNotify, chooseTheme, chooseDensity, sidebarCollapsed: prefs.sidebarCollapsed, toggleSidebar, drawerOpen, setDrawerOpen, paletteOpen, setPaletteOpen,
    shortcutsOpen, setShortcutsOpen, toasts, toast, dismissToast, pending,
    ask: (step, action) => setPending({ step, action }), closePending: () => setPending(null), actionsFor: stepActions, canAct, readOnly: allowed === false, busy, act, newTicketOpen, setNewTicketOpen,
  };
  return (
    <Ctx.Provider value={value}>
      <NowProvider>{children}</NowProvider>
    </Ctx.Provider>
  );
}
