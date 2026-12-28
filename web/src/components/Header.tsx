import { useApp } from "@/app/AppContext";
import { Icon } from "@/components/icons";
import { Logo } from "@/components/Logo";
import { clock } from "@/lib/format";
import type { Route } from "@/lib/prefs";

const TITLES: Record<Route, string> = { inbox: "Inbox", pipeline: "Pipeline", ledger: "Ledger", usage: "Usage", settings: "Settings" };

export function statusSentence(needs: number, blocked: number, running: number, total: number, asking = 0): string {
  const others = asking > 0 ? `${asking} other ${asking === 1 ? "session needs" : "sessions need"} you` : "";
  if (total === 0) return others ? `No tickets. ${others}.` : "No ACP run is active.";
  if (needs + blocked + asking === 0) return running > 0 ? `Nothing needs you. ${running} running.` : "Nothing needs you.";
  const parts = [];
  if (needs > 0) parts.push(`${needs} ${needs === 1 ? "ticket needs" : "tickets need"} you`);
  if (blocked > 0) parts.push(`${blocked} blocked`);
  if (others) parts.push(others);
  return `${parts.join(", ")}. ${running} running.`;
}

export function Header({ showMenu }: { showMenu: boolean }) {
  const app = useApp();
  const sentence = statusSentence(app.counts.needs, app.counts.blocked, app.counts.running, app.steps.length, app.asking);
  const unread = app.snapshot.state?.unreadTickets ?? 0;
  const mac = /Mac|iPhone/.test(navigator.platform);
  return (
    <>
      <header className="topbar">
        {showMenu ? (
          <button type="button" className="btn icon quiet" aria-label="Open menu" onClick={() => app.setDrawerOpen(true)}><Icon name="menu" /></button>
        ) : null}
        {showMenu ? <Logo /> : null}
        <div className="crumb">
          <h1>{TITLES[app.route]}</h1>
          <p className="status-sentence" role="status" aria-live="polite">{app.snapshot.state ? sentence : ""}</p>
        </div>
        {app.canAct ? (
          <button type="button" className="btn primary" onClick={() => app.setNewTicketOpen(true)}>New ticket</button>
        ) : null}
        <button type="button" className="pal-btn" onClick={() => app.setPaletteOpen(true)} aria-haspopup="dialog" aria-keyshortcuts="Meta+K Control+K">
          <span>Search or run a command…</span><kbd className="kbd">{mac ? "⌘K" : "Ctrl K"}</kbd>
        </button>
      </header>
      {app.readOnly ? (
        <div className="banner" role="note">
          <span>Read only<span className="wide-only">: accept, pause, resume, stop, send and new tickets are off</span>. Run <code className="mono">acp dashboard --actions</code><span className="wide-only"> once and open the link it prints to run them here</span>.</span>
        </div>
      ) : null}
      {unread > 0 ? (
        <div className="banner" role="alert">
          <Icon name="warn" className="d" />
          <span>{unread} {unread === 1 ? "ticket" : "tickets"} could not be read.</span> <span className="muted">Run acp state --json to see them.</span>
        </div>
      ) : null}
      {app.snapshot.state?.degraded ? (
        <div className="banner" role="alert">
          <Icon name="warn" className="d" />
          <span>ACP is missing some data: {app.snapshot.state.degraded}</span>
        </div>
      ) : null}
      {app.health === "disconnected" ? (
        <div className="banner" role="alert">
          <Icon name="warn" className="d" />
          <span>Lost connection to ACP{app.lostAt ? ` at ${clock(app.lostAt)}` : ""}. Retrying. Data below is stale and actions are off.</span>
        </div>
      ) : null}
    </>
  );
}
