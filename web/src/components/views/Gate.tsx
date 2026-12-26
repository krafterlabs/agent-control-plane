import { useState, type ReactNode } from "react";
import { useApp } from "@/app/AppContext";
import { CmdLine } from "@/components/ui/CmdLine";
import { copyText } from "@/components/Dialogs";
import { Button } from "@/components/ui/Button";
import { StatePanel } from "@/components/ui/StatePanel";
import { ApiForbiddenError } from "@/lib/api/errors";
import { getDashboardStore } from "@/lib/store/dashboard-store";

function Skeleton({ rows = 6 }: { rows?: number }) {
  return (
    <div aria-busy="true" aria-label="Loading">
      <div className="strip">
        <div className="tile wide"><div className="skeleton" style={{ width: "40%" }} /><div className="skeleton tall" /></div>
        <div className="tile"><div className="skeleton" style={{ width: "50%" }} /><div className="skeleton tall" /></div>
      </div>
      {Array.from({ length: rows }, (_, i) => (<div key={i} className="skeleton row" />))}
    </div>
  );
}

function EmptyRun() {
  const app = useApp();
  const cmd = 'acp role orchestrator && acp launch code-reviewer --text "Review the latest change"';
  return (
    <StatePanel title="No ACP run is active." detail={<>Start one with <code className="mono">{cmd}</code> and it will appear here.</>}>
      <CmdLine command={cmd}><Button size="sm" onClick={async () => app.toast((await copyText(cmd)) ? `Copied: ${cmd}` : "Copy failed", "info")}>Copy</Button></CmdLine>
    </StatePanel>
  );
}

function ErrorPanel() {
  const app = useApp();
  const [busy, setBusy] = useState(false);
  const err = app.snapshot.error;
  const refused = err instanceof ApiForbiddenError;
  const retry = async () => {
    setBusy(true);
    await getDashboardStore().retry();
    setBusy(false);
  };
  return (
    <StatePanel tone="error" title={refused ? "This page cannot read ACP." : "ACP is not answering."}
      detail={refused
        ? "ACP refused this page's address. Open the address that acp dashboard prints."
        : `acp said: ${err?.message ?? "no answer"}. Check that acp is installed and on your PATH.`}>
      {refused ? null : <Button variant="primary" busy={busy} onClick={retry}>{busy ? "Retrying…" : "Retry"}</Button>}
    </StatePanel>
  );
}

export function Gate({ children, needsSteps = false }: { children: ReactNode; needsSteps?: boolean }) {
  const app = useApp();
  if (app.health === "loading") return <Skeleton />;
  if (app.health === "error") return <ErrorPanel />;
  if (needsSteps && app.steps.length === 0) return app.snapshot.state?.unreadTickets ? null : <EmptyRun />;
  return <>{children}</>;
}
