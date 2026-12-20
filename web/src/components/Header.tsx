import { useApp } from "@/app/AppContext";
import { clock } from "@/lib/format";
import type { Route } from "@/lib/prefs";

const TITLES: Record<Route, string> = { inbox: "Inbox", pipeline: "Pipeline", ledger: "Ledger", usage: "Usage" };

export function statusSentence(needs: number, blocked: number, running: number, total: number): string {
  if (total === 0) return "No ACP run is active.";
  if (needs + blocked === 0) return running > 0 ? `Nothing needs you. ${running} running.` : "Nothing needs you.";
  const parts = [];
  if (needs > 0) parts.push(`${needs} ${needs === 1 ? "step needs" : "steps need"} you`);
  if (blocked > 0) parts.push(`${blocked} blocked`);
  return `${parts.join(", ")}. ${running} running.`;
}

export function Header({ showMenu }: { showMenu: boolean }) {
  const app = useApp();
  const sentence = statusSentence(app.counts.needs, app.counts.blocked, app.counts.running, app.steps.length);
  return (
    <>
      <header className="header">
        {showMenu ? (
          <button type="button" className="btn icon" aria-label="Open menu" onClick={() => app.setDrawerOpen(true)}>☰</button>
        ) : null}
        <h1>{TITLES[app.route]}</h1>
        <p className="status-sentence" role="status" aria-live="polite">{app.snapshot.state ? sentence : ""}</p>
        <button type="button" className="btn" onClick={() => app.setPaletteOpen(true)} aria-label="Open command palette">
          <span>Jump to…</span> <span className="kbd">{/Mac|iPhone/.test(navigator.platform) ? "⌘K" : "Ctrl K"}</span>
        </button>
      </header>
      {app.health === "disconnected" ? (
        <div className="banner" role="alert">
          <span className="g d" aria-hidden="true">✕</span>
          <span>Lost connection to ACP{app.lostAt ? ` at ${clock(app.lostAt)}` : ""}. Retrying. Data below is stale and actions are off.</span>
        </div>
      ) : null}
    </>
  );
}
