import { useState, type ReactNode } from "react";
import { useApp } from "@/app/AppContext";
import { copyText } from "@/components/Dialogs";
import { Button } from "@/components/ui/Button";
import { StatePanel } from "@/components/ui/StatePanel";
import { ApiTokenRejectedError } from "@/lib/api/errors";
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
  const cmd = "acp launch";
  return (
    <StatePanel title="No ACP run is active." detail={<>Start one with <code className="mono">{cmd}</code> and it will appear here.</>}>
      <div className="cmdline"><code>{cmd}</code><Button size="sm" onClick={async () => app.toast((await copyText(cmd)) ? `Copied: ${cmd}` : "Copy failed", "info")}>Copy</Button></div>
    </StatePanel>
  );
}

function ErrorPanel() {
  const app = useApp();
  const [busy, setBusy] = useState(false);
  const err = app.snapshot.error;
  const token = err instanceof ApiTokenRejectedError;
  const retry = async () => {
    setBusy(true);
    await getDashboardStore().retry();
    setBusy(false);
  };
  return (
    <StatePanel tone="error" title={token ? "This page cannot read ACP." : "ACP is not answering."}
      detail={token
        ? "The access token is missing or was rejected. Open the link that acp dashboard prints, or run it again."
        : `acp said: ${err?.message ?? "no answer"}. Check that acp is installed and on your PATH.`}>
      {token ? null : <Button variant="primary" busy={busy} onClick={retry}>{busy ? "Retrying…" : "Retry"}</Button>}
    </StatePanel>
  );
}

export function Gate({ children, needsSteps = false }: { children: ReactNode; needsSteps?: boolean }) {
  const app = useApp();
  if (app.health === "loading") return <Skeleton />;
  if (app.health === "error") return <ErrorPanel />;
  if (needsSteps && app.steps.length === 0) return <EmptyRun />;
  return <>{children}</>;
}
