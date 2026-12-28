import { useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { CmdLine } from "@/components/ui/CmdLine";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { commandFor, buttonTone } from "@/lib/domain/actions";
import { elapsedMs, stepLabel } from "@/lib/domain/steps";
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
  const now = useNow();
  const p = app.pending;
  const [text, setText] = useState("");
  const [running, setRunning] = useState(false);
  useEffect(() => { setText(""); setRunning(false); }, [p?.step.id, p?.action.kind]);
  const live = p ? app.steps.find((x) => x.id === p.step.id) : undefined;
  const moved = !running && p !== null && live?.acpState !== p.step.acpState;
  useEffect(() => {
    if (!moved) return;
    app.closePending();
    app.toast("The ticket changed state. Check it and try again.", "warn");
  }, [moved]);
  if (!p) return null;
  const { step, action } = p;
  const needsText = action.kind === "send" || action.kind === "fail" || action.kind === "stop";
  const run = async () => {
    setRunning(true);
    const ok = await app.act({ action: action.kind, ticket: step.id, text }, `${action.label}: ${stepLabel(step)}`);
    if (ok) app.closePending();
    else setRunning(false);
  };
  const command = commandFor(action.kind, step.id, text);
  const ran = elapsedMs(step, now);
  const ranFor = action.confirm && action.kind !== "accept" && ran !== null ? ` It has run for ${duration(ran)}.` : "";
  const copy = async () => {
    const ok = await copyText(command);
    app.toast(ok ? `Copied: ${command}` : `Copy failed. Select the command and copy it by hand.`, ok ? "info" : "warn");
    if (ok) app.closePending();
  };
  const title = action.confirm ? `${action.label} ${stepLabel(step)}?` : `${action.label}: ${stepLabel(step)}`;
  return (
    <Dialog open onOpenChange={(o) => { if (!o) app.closePending(); }}>
      <DialogContent role={action.confirm ? "alertdialog" : "dialog"} aria-describedby="cmd-desc">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription id="cmd-desc">
            {app.canAct
              ? `This runs as you, the operator.${ranFor}`
              : `This console is read-only, so it cannot run the command for you.${ranFor} Run this in a terminal where you are enrolled as orchestrator, or restart it with acp dashboard --actions:`}
          </DialogDescription>
        </DialogHeader>
        <form className="flex flex-col gap-3 text-(length:--text)" onSubmit={(e) => { e.preventDefault(); void (app.canAct ? run() : copy()); }}>
          {needsText ? (
            <label>
              <span className="muted">{action.kind === "send" ? "Message" : "Reason"}</span>
              <input className="field" value={text} onChange={(e) => setText(e.target.value)} autoFocus={!action.confirm} placeholder={action.kind === "send" ? "One line for the worker" : action.kind === "stop" ? "Why it should stop" : "Why it failed"} />
            </label>
          ) : null}
          {app.canAct ? null : <CmdLine command={command} />}
          <div className="flex justify-end gap-2">
            <button type="button" className="btn" onClick={app.closePending}>Cancel</button>
            <button type="submit" className={`btn ${buttonTone({ kind: action.kind, primary: true })}`} disabled={app.busy || (action.kind === "send" && text.trim() === "")} autoFocus={action.confirm && !needsText && action.kind !== "accept"}>{app.canAct ? action.label : "Copy command"}</button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}

const SHORTCUTS: [string, [string, string][]][] = [
  ["Anywhere", [["Command palette", "Ctrl K  or  /"], ["Shortcut list", "?"], ["Sidebar", "["], ["Theme", "t"], ["Close top layer", "Esc"]]],
  ["Go to", [["Inbox", "g i"], ["Pipeline", "g p"], ["Ledger", "g l"], ["Usage", "g u"], ["Settings", "g s"]]],
  ["In the inbox", [["Next or previous ticket", "j  k"], ["Open details", "Enter"]]],
  ["In the run map", [["Pan", "Arrows"], ["Zoom in or out", "+  -"], ["Fit the whole run", "0"]]],
];

export function ShortcutsDialog() {
  const app = useApp();
  return (
    <Dialog open={app.shortcutsOpen} onOpenChange={app.setShortcutsOpen}>
      <DialogContent>
        <DialogHeader><DialogTitle>Keyboard shortcuts</DialogTitle><DialogDescription>Ctrl K works while typing; the others work outside fields.</DialogDescription></DialogHeader>
        <div className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-2 text-(length:--text)">
          {SHORTCUTS.map(([title, rows]) => (
            <div key={title} className="contents">
              <h3 className="col-span-full mt-2 text-xs text-muted">{title}</h3>
              {rows.map(([name, keys]) => (<div key={name} className="contents"><span>{name}</span><span className="kbd">{keys}</span></div>))}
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
    <div className="fixed right-4 bottom-4 z-[90] flex max-w-[min(26.25rem,calc(100vw-2*var(--space-4)))] flex-col gap-2" role="region" aria-label="Notifications" aria-live="polite">
      {app.toasts.map((t) => (
        <div key={t.id} className={`toast flex items-center gap-3 rounded-lg border-[0.0625rem] border-line bg-raised p-3 shadow-(--shadow-md) text-(length:--text) ${t.tone === "warn" ? "warn" : ""}`}>
          <span className="min-w-0 flex-1 wrap-anywhere">{t.message}</span>
          <button type="button" className="btn quiet sm" onClick={() => app.dismissToast(t.id)}>Dismiss</button>
        </div>
      ))}
    </div>
  );
}
