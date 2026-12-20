import type { ReactNode } from "react";
import { useApp } from "@/app/AppContext";
import { copyText } from "@/components/Dialogs";
import { ApiTokenRejectedError } from "@/lib/api/errors";

export function Skeleton({ rows = 6 }: { rows?: number }) {
  return (
    <div aria-busy="true" aria-label="Loading">
      <div className="strip">
        <div className="tile wide"><div className="skeleton" style={{ width: "40%" }} /><div className="skeleton" style={{ height: 40 }} /></div>
        <div className="tile"><div className="skeleton" style={{ width: "50%" }} /><div className="skeleton" style={{ height: 40 }} /></div>
      </div>
      {Array.from({ length: rows }, (_, i) => (<div key={i} className="skeleton" style={{ height: 36, marginBottom: 6 }} />))}
    </div>
  );
}

export function EmptyRun() {
  const app = useApp();
  const cmd = "acp launch";
  return (
    <div className="empty">
      <h2>No ACP run is active.</h2>
      <p className="muted">Start one with <code className="mono">{cmd}</code> and it will appear here.</p>
      <div className="cmdline"><code>{cmd}</code><button type="button" className="btn sm" onClick={async () => app.toast((await copyText(cmd)) ? `Copied: ${cmd}` : "Copy failed", "info")}>Copy</button></div>
    </div>
  );
}

export function ErrorPanel() {
  const app = useApp();
  const err = app.snapshot.error;
  const token = err instanceof ApiTokenRejectedError;
  return (
    <div className="empty" role="alert">
      <h2>{token ? "This page cannot read ACP." : "ACP is not answering."}</h2>
      <p className="muted">
        {token
          ? "The access token is missing or was rejected. Open the link that `acp dashboard` prints, or run it again."
          : "The dashboard could not reach `acp`. Check that it is installed and on your PATH, then retry."}
      </p>
      <button type="button" className="btn primary" onClick={() => window.location.reload()}>Retry</button>
    </div>
  );
}

export function Gate({ children, needsSteps = false }: { children: ReactNode; needsSteps?: boolean }) {
  const app = useApp();
  if (app.health === "loading") return <Skeleton />;
  if (app.health === "error") return <ErrorPanel />;
  if (needsSteps && app.steps.length === 0) return <EmptyRun />;
  return <>{children}</>;
}
