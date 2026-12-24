import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { BREAKPOINT_FULL, BREAKPOINT_RAIL } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { Icon, type IconName } from "@/components/icons";
import { Logo } from "@/components/Logo";
import { RadioMenu } from "@/components/Menu";
import { familiesOf, providerGlyph } from "@/lib/domain/providers";
import { quotaByProvider, quotaLevel } from "@/lib/domain/quota";
import { providerFamily } from "@/lib/domain/steps";
import { ago, clock } from "@/lib/format";
import type { Route } from "@/lib/prefs";
import { useTheme } from "@/lib/theme/ThemeProvider";
import type { Density, ThemeMode } from "@/lib/theme/constants";

export type SidebarMode = "full" | "rail" | "drawer";

export function useSidebarMode(collapsed: boolean): SidebarMode {
  const w = useWidth();
  if (w < BREAKPOINT_RAIL) return "drawer";
  if (w < BREAKPOINT_FULL || collapsed) return "rail";
  return "full";
}

const NAV: { route: Route; label: string; icon: IconName; key: string }[] = [
  { route: "inbox", label: "Inbox", icon: "inbox", key: "g i" },
  { route: "pipeline", label: "Pipeline", icon: "pipeline", key: "g p" },
  { route: "ledger", label: "Ledger", icon: "ledger", key: "g l" },
  { route: "usage", label: "Usage", icon: "usage", key: "g u" },
  { route: "settings", label: "Settings", icon: "settings", key: "g s" },
];

const THEME_LABEL: Record<ThemeMode, string> = { dark: "Dark", light: "Light", auto: "Auto" };
const DENSITY_LABEL: Record<Density, string> = { compact: "Compact", comfortable: "Comfortable" };

export function Sidebar({ mode }: { mode: SidebarMode }) {
  const app = useApp();
  const now = useNow();
  const { mode: theme, setMode, density, setDensity } = useTheme();
  const attention = app.counts.needs + app.counts.blocked;
  const rows = app.snapshot.state?.quota ?? [];
  const families = familiesOf([...app.steps.map((s) => s.provider), ...rows.map((r) => providerFamily(r.provider))]);
  const quota = quotaByProvider(rows);
  const live = app.health === "live";
  const conn = live ? "Connected" : app.health === "loading" ? "Connecting" : app.health === "stale" ? "Stale" : "Disconnected";
  const updated = app.lastDataAt ? ` · updated ${clock(app.lastDataAt)}` : "";
  const open = mode === "drawer" ? app.drawerOpen : true;
  const rail = mode === "rail";

  return (
    <>
      {mode === "drawer" && app.drawerOpen ? <div className="scrim" onClick={() => app.setDrawerOpen(false)} aria-hidden="true" /> : null}
      <aside className="sidebar" data-mode={mode} data-open={open} aria-label="Sidebar" {...(mode === "drawer" && !open ? { inert: true } : {})}>
        <div className="brand">
          <Logo size={1.75} />
          <span className="brand-name">ACP Console<small className="mono">{window.location.host}</small></span>
          {mode === "full" ? (
            <button type="button" className="btn quiet icon sidebar-toggle" onClick={app.toggleSidebar} aria-label="Collapse sidebar" title="Collapse sidebar ([)"><Icon name="side" /></button>
          ) : null}
        </div>
        {rail && app.sidebarCollapsed ? (
          <button type="button" className="navitem" onClick={app.toggleSidebar} aria-label="Expand sidebar" title="Expand sidebar ([)">
            <span className="ico"><Icon name="side" /></span>
          </button>
        ) : null}
        <nav className="nav" aria-label="Views">
          {NAV.map((n) => (
            <button key={n.route} type="button" className="navitem" aria-current={app.route === n.route ? "page" : undefined} onClick={() => app.go(n.route)} title={`${n.label} (${n.key})`} aria-label={rail ? n.label : undefined}>
              <span className="ico"><Icon name={n.icon} /></span>
              <span className="label">{n.label}</span>
              {n.route === "inbox" && attention > 0 ? <span className="badge" aria-label={`${attention} need attention`}>{attention}</span> : null}
            </button>
          ))}
        </nav>
        <div className="navgroup nav-prov" role="group" aria-label="Providers">
          <div className="navlabel">Providers</div>
          {families.length === 0 ? <div className="navlabel muted">None yet</div> : null}
          {families.map((f) => {
            const q = quota.find((x) => providerFamily(x.provider) === f);
            const past = q?.weekly != null && quotaLevel(q.weekly, q.ceiling) !== "under";
            return (
              <button key={f} type="button" className="navitem" aria-pressed={app.view.provider === f} onClick={() => app.setView({ provider: app.view.provider === f ? null : f })} title={rail ? `${f}${q?.weekly != null ? ` ${q.weekly}%` : ""}` : undefined} aria-label={rail ? f : undefined}>
                <span className="ico pglyph" aria-hidden="true">{providerGlyph(f)}</span>
                <span className="label">{f}</span>
                {q?.weekly != null ? <span className="pq" data-past={past}>{past ? "▲ " : ""}{q.weekly}%</span> : null}
              </button>
            );
          })}
        </div>
        <div className="spacer" />
        <div className="foot">
          <div className="navitem conn" role="status" title={app.lastDataAt ? `Updated ${ago(app.lastDataAt, now)}` : conn}>
            <span className="ico"><span className="dotc" data-live={live} aria-hidden="true" /></span>
            <span className="label">{conn}{updated}</span>
          </div>
          <button type="button" className="navitem" aria-pressed={app.notify} onClick={() => app.setNotify(!app.notify)} title="Browser notifications for Needs you and Blocked" aria-label={`Notify: ${app.notify ? "on" : "off"}`}>
            <span className="ico"><Icon name="bell" /></span>
            <span className="label">Notify <b>{app.notify ? "on" : "off"}</b></span>
          </button>
          <RadioMenu label="Theme" icon="theme" value={theme} display={THEME_LABEL[theme]} options={(["dark", "light", "auto"] as const).map((m) => ({ value: m, label: THEME_LABEL[m] }))} onChange={(x) => setMode(x as ThemeMode)} />
          <RadioMenu label="Density" icon="density" value={density} display={DENSITY_LABEL[density]} options={(["compact", "comfortable"] as const).map((d) => ({ value: d, label: DENSITY_LABEL[d] }))} onChange={(x) => setDensity(x as Density)} />
        </div>
      </aside>
    </>
  );
}
