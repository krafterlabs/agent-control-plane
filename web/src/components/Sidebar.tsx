import { useApp } from "@/app/AppContext";
import { BREAKPOINT_FULL, BREAKPOINT_RAIL } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { ProviderMark } from "@/components/glyphs";
import { providerGlyph } from "@/lib/domain/providers";
import { quotaByProvider, quotaLevel } from "@/lib/domain/quota";
import { providerFamily } from "@/lib/domain/steps";
import { ago, clock } from "@/lib/format";
import type { Route } from "@/lib/prefs";
import { useTheme } from "@/lib/theme/ThemeProvider";

export type SidebarMode = "full" | "rail" | "drawer";

export function useSidebarMode(collapsed: boolean): SidebarMode {
  const w = useWidth();
  if (w < BREAKPOINT_RAIL) return "drawer";
  if (w < BREAKPOINT_FULL || collapsed) return "rail";
  return "full";
}

const NAV: { route: Route; label: string; icon: string; key: string }[] = [
  { route: "inbox", label: "Inbox", icon: "▤", key: "g i" },
  { route: "pipeline", label: "Pipeline", icon: "⇢", key: "g p" },
  { route: "ledger", label: "Ledger", icon: "☰", key: "g l" },
  { route: "usage", label: "Usage", icon: "◔", key: "g u" },
];

export function Sidebar({ mode }: { mode: SidebarMode }) {
  const app = useApp();
  const { mode: theme, setMode, density, setDensity } = useTheme();
  const attention = app.counts.needs + app.counts.blocked;
  const rows = app.snapshot.state?.quota ?? [];
  const families = [...new Set([...app.steps.map((s) => s.provider), ...rows.map((r) => providerFamily(r.provider))])].sort();
  const quota = quotaByProvider(rows);
  const conn =
    app.health === "live" ? "Connected" : app.health === "loading" ? "Connecting" : app.health === "stale" ? "Stale" : "Disconnected";
  const open = mode === "drawer" ? app.drawerOpen : true;

  return (
    <>
      {mode === "drawer" && app.drawerOpen ? <div className="scrim" onClick={() => app.setDrawerOpen(false)} aria-hidden="true" /> : null}
      <aside className="sidebar" data-mode={mode} data-open={open} aria-label="Sidebar" {...(mode === "drawer" && !open ? { inert: true } : {})}>
        <div className="brand">
          <span className="logo" aria-hidden="true">A</span>
          <span className="brand-name">ACP Console</span>
          {mode === "full" ? (
            <button type="button" className="btn quiet icon sidebar-toggle" onClick={app.toggleSidebar} aria-label="Collapse sidebar" title="Collapse sidebar ([)">«</button>
          ) : null}
        </div>
        {mode === "rail" && app.sidebarCollapsed ? (
          <button type="button" className="navitem" onClick={app.toggleSidebar} aria-label="Expand sidebar" title="Expand sidebar ([)">
            <span className="ico" aria-hidden="true">»</span>
          </button>
        ) : null}
        <nav className="nav" aria-label="Views">
          {NAV.map((n) => (
            <button key={n.route} type="button" className="navitem" aria-current={app.route === n.route ? "page" : undefined} onClick={() => app.go(n.route)} title={`${n.label} (${n.key})`} aria-label={mode === "rail" ? n.label : undefined}>
              <span className="ico" aria-hidden="true">{n.icon}</span>
              <span className="label">{n.label}</span>
              {n.route === "inbox" && attention > 0 ? <span className="badge" aria-label={`${attention} need attention`}>{attention}</span> : null}
            </button>
          ))}
        </nav>
        <div className="navgroup nav-extra" role="group" aria-label="Providers">
          <div className="navlabel">Providers</div>
          {families.length === 0 ? <div className="navlabel">None yet</div> : null}
          {families.map((f) => {
            const q = quota.find((x) => providerFamily(x.provider) === f);
            const past = q?.weekly != null && quotaLevel(q.weekly, q.ceiling) !== "under";
            return (
              <button key={f} type="button" className="navitem" aria-pressed={app.view.provider === f} onClick={() => app.setView({ provider: app.view.provider === f ? null : f })}>
                <span className="ico" aria-hidden="true">{providerGlyph(f, families)}</span>
                <span className="label">{f}</span>
                {q?.weekly != null ? <span className="pq" style={past ? { color: "var(--color-warning)" } : undefined}>{past ? "▲ " : ""}{q.weekly}%</span> : null}
              </button>
            );
          })}
        </div>
        <div className="spacer" />
        <div className="foot">
          <div className="foot-text" role="status">
            <div><span className="sg" data-s={app.health === "live" ? "done" : "blocked"} aria-hidden="true">{app.health === "live" ? "✓" : "✕"}</span> {conn}</div>
            <div className="mono muted">{window.location.host}</div>
            {app.lastDataAt ? <div className="muted">Updated {ago(app.lastDataAt, app.now)} ({clock(app.lastDataAt)})</div> : null}
          </div>
          <button type="button" className="btn sm" aria-pressed={app.notify} onClick={() => app.setNotify(!app.notify)} title="Browser notifications for Needs you and Blocked">
            <span aria-hidden="true">{app.notify ? "◉" : "○"}</span> Notify: {app.notify ? "on" : "off"}
          </button>
          <div className="seg" role="group" aria-label="Theme">
            {(["light", "dark", "auto"] as const).map((m) => (
              <button key={m} type="button" aria-pressed={theme === m} onClick={() => setMode(m)}>{m === "auto" ? "Auto" : m === "dark" ? "Dark" : "Light"}</button>
            ))}
          </div>
          <div className="seg" role="group" aria-label="Density">
            {(["compact", "comfortable"] as const).map((d) => (
              <button key={d} type="button" aria-pressed={density === d} onClick={() => setDensity(d)}>{d === "compact" ? "Compact" : "Comfortable"}</button>
            ))}
          </div>
        </div>
      </aside>
    </>
  );
}
