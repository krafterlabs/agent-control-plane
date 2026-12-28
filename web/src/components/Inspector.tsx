import { useEffect, useRef } from "react";
import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { ProviderMark, StateChip } from "@/components/glyphs";
import { activityWords, costText, elapsedMs, isAsking, pendingDeps, STATE_WORD, type Step, labelOf, stepLabel, namedReason } from "@/lib/domain/steps";
import { clock, duration, stamp } from "@/lib/format";
import { buttonText, buttonTone } from "@/lib/domain/actions";
import { TicketDetail } from "@/components/TicketDetail";

function scopeText(scope: Step["scope"]): string {
  return Array.isArray(scope) ? scope.join(", ") : scope;
}

export function Inspector({ mode }: { mode: "docked" | "sheet" }) {
  const app = useApp();
  const now = useNow();
  const step = app.selected;
  const closeRef = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (!app.peek) closeRef.current?.focus();
  }, []);
  if (!step) return null;
  const waiting = pendingDeps(step, app.steps);
  const actions = app.actionsFor(step);
  const history = app.snapshot.events.filter((e) => e.ticket === step.id && ((e.kind === "state" && e.from !== "") || e.kind === "new" || e.kind === "stalled")).slice(0, 8);
  const disabled = app.health === "disconnected";
  const link = (id: string) => (
    <button key={id} type="button" className="btn quiet sm mono" onClick={() => app.select(id)}>{labelOf(app.steps, id)}</button>
  );

  return (
    <aside className="inspector" data-mode={mode} aria-label={`Details of ${stepLabel(step)}`} onKeyDown={(e) => { if (e.key === "Escape") { e.stopPropagation(); app.select(null); } }}>
      <div className="mb-3 flex items-center gap-2">
        <h2 className="min-w-0 flex-1 font-mono text-md wrap-anywhere">{stepLabel(step)}</h2>
        <StateChip state={step.state} />
        <button ref={closeRef} type="button" className="btn quiet icon" aria-label="Close details" onClick={() => app.select(null)}>✕</button>
      </div>
      {step.state === "needs" || step.state === "blocked" ? (
        <div className={`needbox${step.state === "blocked" ? " blocked" : ""}`}>
          <p>
            <strong>{STATE_WORD[step.state]}.</strong>{" "}
            {isAsking(step)
              ? `${stepLabel(step)} ${activityWords("waiting_input", step.activity?.tool, step.activity?.heuristic).replace("asking?", "may be asking")}. Answer it in the worker's terminal.`
              : step.state === "needs"
              ? `${stepLabel(step)} reported${step.reason ? `: ${namedReason(step.reason, app.steps)}` : ""}. Accept it or close it as failed.`
              : `${namedReason(step.reason ?? "", app.steps) || "It cannot continue"}. Close it as failed, then run it again.`}
          </p>
          <div className="flex flex-wrap gap-2">
            {actions.map((a) => (
              <button key={a.kind} type="button" className={`btn sm ${buttonTone(a, app.canAct)}`} onClick={() => app.ask(step, a)} disabled={disabled} title={disabled ? "Lost connection to ACP" : undefined}>{buttonText(a, app.canAct)}</button>
            ))}
          </div>
        </div>
      ) : actions.length > 0 ? (
        <div className="mt-3 flex gap-2">
          {actions.map((a) => (
            <button key={a.kind} type="button" className="btn sm" onClick={() => app.ask(step, a)} disabled={disabled}>{buttonText(a, app.canAct)}</button>
          ))}
        </div>
      ) : null}
      <TicketDetail key={`${step.id} ${step.acpState} ${step.attempt}`} ticket={step.id} />
      <h3 className="mt-4 mb-2 text-xs font-semibold text-muted">Properties</h3>
      <dl className="grid grid-cols-[max-content_1fr] gap-x-3 gap-y-1 text-(length:--text) [&>dd]:min-w-0 [&>dd]:wrap-anywhere [&>dt]:text-muted">
        {step.providerKey ? <><dt>Provider</dt><dd><ProviderMark family={step.provider} /> <span className="muted mono">{step.providerKey}</span></dd></> : null}
        <dt>Role</dt><dd>{step.role}</dd>
        {step.goal ? (<><dt>Goal</dt><dd>{step.goal}</dd></>) : null}
        <dt>Ticket id</dt><dd className="mono">{step.id}</dd>
        <dt>ACP state</dt><dd>{step.acpState}</dd>
        <dt>Attempt</dt><dd className="mono">{step.attempt}</dd>
        <dt>Owner</dt><dd>{step.owner}</dd>
        {step.review ? (<><dt>Review</dt><dd>{step.review === "pass" ? "Passed" : "Failed"}</dd></>) : null}
        {step.tokens === undefined ? null : <><dt>Cost</dt><dd>{costText(step)}</dd></>}
        <dt>Write scope</dt><dd className="mono">{scopeText(step.scope)}</dd>
        {step.startedAt !== null ? (<><dt>Launched</dt><dd>{stamp(step.startedAt, now)}</dd></>) : null}
        {elapsedMs(step, now) !== null ? (<><dt>Took</dt><dd>{duration(elapsedMs(step, now))}{step.acpState === "running" ? " so far" : ""}</dd></>) : null}
        {waiting.length > 0 ? (<><dt>Waiting on</dt><dd>{waiting.map(link)}</dd></>) : null}
        {step.deps.length > 0 ? (<><dt>Depends on</dt><dd>{step.deps.map(link)}</dd></>) : null}
        {step.dependents.length > 0 ? (<><dt>Blocks</dt><dd>{step.dependents.map(link)}</dd></>) : null}
      </dl>
      <h3 className="mt-4 mb-2 text-xs font-semibold text-muted">Activity</h3>
      <ul className="flex flex-col gap-1 text-(length:--text) [&>li]:flex [&>li]:gap-3 [&_time]:flex-none [&_time]:text-muted">
        {step.activity && step.activity.state !== "unknown" ? (
          <li><time>{step.activity.since ? clock(Date.parse(step.activity.since)) : "now"}</time><span>{activityWords(step.activity.state, step.activity.tool, step.activity.heuristic)}{step.activity.heuristic ? " (guessed from the screen)" : ""}</span></li>
        ) : null}
        {history.map((e) => (
          <li key={`${e.time}-${e.kind}-${e.to}`}><time>{clock(Date.parse(e.time))}</time><span>{e.kind === "new" ? `Created as ${e.to}` : e.kind === "stalled" ? "Stalled" : `${e.from} to ${e.to}`}</span></li>
        ))}
        {!step.activity && history.length === 0 ? <li className="muted">No activity recorded since this page opened.</li> : null}
      </ul>
    </aside>
  );
}
