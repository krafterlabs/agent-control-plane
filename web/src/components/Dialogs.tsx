import { useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { commandFor } from "@/lib/domain/actions";
import { duration } from "@/lib/format";

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    return false;
  }
}

export function CommandDialog() {
  const app = useApp();
  const p = app.pending;
  const [text, setText] = useState("");
  useEffect(() => setText(""), [p?.step.id, p?.action.kind]);
  if (!p) return null;
  const { step, action } = p;
  const needsText = action.kind === "send" || action.kind === "fail";
  const command = commandFor(action.kind, step.id, text);
  const ranFor = step.elapsedMs !== null ? ` It has run for ${duration(step.elapsedMs)}.` : "";
  const copy = async () => {
    const ok = await copyText(command);
    app.toast(ok ? `Copied: ${command}` : `Copy failed. Select the command and copy it by hand.`, ok ? "info" : "warn");
    if (ok) app.closePending();
  };
  const title = action.confirm ? `${action.label} ${step.id}?` : `${action.label}: ${step.id}`;
  return (
    <Dialog open onOpenChange={(o) => { if (!o) app.closePending(); }}>
      <DialogContent role={action.confirm ? "alertdialog" : "dialog"} aria-describedby="cmd-desc">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription id="cmd-desc">
            This console is read-only, so it cannot run the command for you.{action.confirm ? ranFor : ""} Run this in a terminal where you are enrolled as orchestrator:
          </DialogDescription>
        </DialogHeader>
        <div className="dlg-body">
          {needsText ? (
            <label>
              <span className="muted">{action.kind === "send" ? "Message" : "Reason"}</span>
              <input className="field" value={text} onChange={(e) => setText(e.target.value)} autoFocus={!action.confirm} placeholder={action.kind === "send" ? "One line for the worker" : "Why it failed"} />
            </label>
          ) : null}
          <div className="cmdline"><code>{command}</code></div>
          <div className="dlg-actions">
            <button type="button" className="btn" onClick={app.closePending}>Cancel</button>
            <button type="button" className={`btn ${action.kind === "fail" ? "danger" : "primary"}`} onClick={copy} disabled={action.kind === "send" && text.trim() === ""} autoFocus={action.confirm && !needsText}>Copy command</button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}

const SHORTCUTS: [string, [string, string][]][] = [
  ["Anywhere", [["Command palette", "Ctrl K  or  /"], ["Shortcut list", "?"], ["Sidebar", "["], ["Theme", "t"], ["Close top layer", "Esc"]]],
  ["Go to", [["Inbox", "g i"], ["Pipeline", "g p"], ["Ledger", "g l"], ["Usage", "g u"]]],
  ["In the inbox", [["Next or previous step", "j  k"], ["Open details", "Enter"]]],
  ["In the run map", [["Pan", "Arrows"], ["Zoom in or out", "+  -"], ["Fit the whole run", "0"]]],
];

export function ShortcutsDialog() {
  const app = useApp();
  return (
    <Dialog open={app.shortcutsOpen} onOpenChange={app.setShortcutsOpen}>
      <DialogContent>
        <DialogHeader><DialogTitle>Keyboard shortcuts</DialogTitle><DialogDescription>Ctrl K works while typing; the others work outside fields.</DialogDescription></DialogHeader>
        <div className="sc-grid">
          {SHORTCUTS.map(([title, rows]) => (
            <div key={title} style={{ display: "contents" }}>
              <h3>{title}</h3>
              {rows.map(([name, keys]) => (<div key={name} style={{ display: "contents" }}><span>{name}</span><span className="kbd">{keys}</span></div>))}
            </div>
          ))}
        </div>
      </DialogContent>
    </Dialog>
  );
}

export function Toasts() {
  const app = useApp();
  return (
    <div className="toasts" role="region" aria-label="Notifications" aria-live="polite">
      {app.toasts.map((t) => (
        <div key={t.id} className={`toast${t.tone === "warn" ? " warn" : ""}`}>
          <span className="msg">{t.message}</span>
          <button type="button" className="btn quiet sm" onClick={() => app.dismissToast(t.id)}>Dismiss</button>
        </div>
      ))}
    </div>
  );
}
