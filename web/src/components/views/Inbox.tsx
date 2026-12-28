import { useApp } from "@/app/AppContext";
import { BREAKPOINT_RAIL } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { useNow } from "@/app/useNow";
import { ProviderMark, StateGlyph } from "@/components/glyphs";
import { FilterTags } from "@/components/FilterBar";
import { Icon } from "@/components/icons";
import { Gate } from "@/components/views/Gate";
import { QuotaTile, QueueTile } from "@/components/views/Strip";
import { quotaByProvider, quotaLevel } from "@/lib/domain/quota";
import { activityWords, elapsedMs, isAsking, namedReason, providerFamily, STATE_WORD, type Step, stepLabel, waitText } from "@/lib/domain/steps";
import type { AgentSession } from "@/lib/api/types";
import { duration } from "@/lib/format";
import { buttonText, buttonTone } from "@/lib/domain/actions";

type High = { provider: string; weekly: number | null; ceiling: number | null };

function alertLead(h: High): string {
  const level = quotaLevel(h.weekly ?? 0, h.ceiling);
  if (h.ceiling === null) return `${h.provider} is over the 70% warning line.`;
  return level === "past" ? `${h.provider} is past its weekly ceiling.` : `${h.provider} is near its weekly ceiling.`;
}

function alertDetail(h: High): string {
  if (h.ceiling === null) return `${h.weekly}% of weekly, no ceiling set.`;
  const past = quotaLevel(h.weekly ?? 0, h.ceiling) === "past";
  return `${h.weekly}% of weekly, ceiling ${h.ceiling}%.${past ? ` New ${h.provider} work waits.` : ""}`;
}

function latest(step: Step, all: Step[]): string {
  if (isAsking(step)) return activityWords("waiting_input", step.activity?.tool, step.activity?.heuristic);
  if (step.state === "queued" || step.state === "paused") return waitText(step, all);
  if (step.reason) return namedReason(step.reason, all);
  if (step.acpState === "reported" && !step.review) return "Report ready";
  if (step.review) return step.review === "pass" ? "Review passed" : "Review failed";
  if (step.activity && step.activity.state !== "unknown") return step.activity.state;
  return step.role;
}

function sessionWords(a: AgentSession): string {
  return activityWords(a.state, a.tool);
}

function OtherSessions() {
  const app = useApp();
  const now = useNow();
  const { tab, provider, query } = app.view;
  const sessions = (app.snapshot.state?.agents ?? []).filter(
    (a) => (tab === "all" || (tab === "needs" && a.state === "waiting_input")) && (provider === null || a.provider === provider) && (a.folder || a.provider || "session").toLowerCase().includes(query.trim().toLowerCase()),
  );
  if (sessions.length === 0) return null;
  const known = sessions.filter((a) => a.state !== "unknown").sort((a, b) => Number(b.state === "waiting_input") - Number(a.state === "waiting_input"));
  const silent = sessions.length - known.length;
  return (
    <section className="group" aria-labelledby="g-sessions">
      <h2 id="g-sessions" className="ghead">Other sessions <span className="n">{sessions.length}</span></h2>
      <ul className="rows">
        {known.map((a, i) => {
          const since = a.since ? duration(now - Date.parse(a.since)) : "";
          return (
            <li key={i} className="irow session" data-s={a.state === "waiting_input" ? "needs" : a.state === "working" ? "running" : "paused"}>
              <StateGlyph state={a.state === "waiting_input" ? "needs" : a.state === "working" ? "running" : "paused"} />
              <span className="id">{a.folder || a.provider || "session"}</span>
              <span className="what">{sessionWords(a)}</span>
              <ProviderMark family={providerFamily(a.provider)} />
              <span className="took">{since}</span>
              <span className="acts" />
              <span className="sub">{[sessionWords(a), since].filter(Boolean).join(" · ")}</span>
            </li>
          );
        })}
        {silent > 0 ? <li className="p-3 text-(length:--text) text-muted">{silent} {silent === 1 ? "session" : "sessions"} with no activity yet</li> : null}
      </ul>
    </section>
  );
}

function Row({ step }: { step: Step }) {
  const app = useApp();
  const now = useNow();
  const live = step.acpState === "running" || step.state === "queued" || step.state === "paused";
  const actions = app.actionsFor(step).filter((a) => (app.canAct && live) || (a.primary && step.acpState !== "running" && !isAsking(step)));
  const took = duration(elapsedMs(step, now));
  const off = app.health === "disconnected";
  return (
    <li className="irow" data-row={step.id} data-s={step.state} data-selected={app.selectedId === step.id} onClick={() => app.select(step.id)}>
      <StateGlyph state={step.state} />
      <button type="button" className="id btn quiet sm mono" style={{ justifyContent: "flex-start", padding: 0 }} onClick={(e) => { e.stopPropagation(); app.select(step.id); }} aria-label={`${stepLabel(step)}, ${STATE_WORD[step.state]}. Open details`}>{stepLabel(step)}</button>
      <span className="what">{latest(step, app.steps)}</span>
      <ProviderMark family={step.provider} />
      <span className="took">{took}</span>
      <span className="acts">
        {actions.map((a) => {
          const review = app.canAct && a.kind === "accept";
          return (
            <button key={a.kind} type="button" className={`btn sm ${buttonTone(a, app.canAct)}`} disabled={off} title={off ? "Lost connection to ACP" : undefined} onClick={(e) => { e.stopPropagation(); if (review) app.select(step.id); else app.ask(step, a); }}>{review ? "Review" : buttonText(a, app.canAct)}</button>
          );
        })}
      </span>
      <span className="sub">{[STATE_WORD[step.state], latest(step, app.steps), took].filter(Boolean).join(" · ")}</span>
    </li>
  );
}

export function InboxView() {
  const app = useApp();
  const high = quotaByProvider(app.snapshot.state?.quota ?? []).filter((q) => q.weekly !== null && quotaLevel(q.weekly, q.ceiling) !== "under");
  const total = app.groups.reduce((n, g) => n + g.steps.length, 0);
  const power = app.snapshot.state?.power;
  const narrow = useWidth() < BREAKPOINT_RAIL;
  const strip = <div className="strip"><QuotaTile /><QueueTile /></div>;
  return (
    <Gate needsSteps={!app.snapshot.state?.agents?.length}>
      {high.map((h) => (
        <div key={h.provider} className="alert" role="status">
          <Icon name="warn" className="w" />
          <span className="t"><b>{alertLead(h)}</b> <span className="muted">{alertDetail(h)}</span></span>
          <button type="button" className="btn sm" onClick={() => app.go("usage")}>View usage</button>
        </div>
      ))}
      {power?.warn && (app.snapshot.state?.summary.running ?? 0) > 0 ? (
        <div className="alert" role="status">
          <Icon name="warn" className="w" />
          <span className="t"><b>This computer is on battery.</b> <span className="muted">{power.detail}</span></span>
        </div>
      ) : null}
      {narrow ? null : strip}
      <FilterTags />
      <div onPointerEnter={() => app.pinList(true)} onPointerLeave={() => app.pinList(false)} onFocus={() => app.pinList(true)} onBlur={(e) => { if (!e.currentTarget.contains(e.relatedTarget)) app.pinList(false); }}>
        {app.asking > 0 ? <OtherSessions /> : null}
        {total === 0 && app.steps.length > 0 ? <p className="p-3 text-(length:--text) text-muted">No ticket matches these filters. <button type="button" className="btn sm" onClick={app.clearView}>Clear filters</button></p> : null}
        {app.groups.map((g) => {
          const open = !app.folded.includes(g.key);
          return (
            <section key={g.key} className="group" aria-labelledby={`g-${g.key}`}>
              <h2 style={{ margin: 0, fontSize: "inherit" }}>
                <button id={`g-${g.key}`} type="button" className="ghead" aria-expanded={open} onClick={() => app.toggleFold(g.key)}>
                  <Icon name="chev" className="chev" />
                  {g.state ? <StateGlyph state={g.state} pulse={false} /> : null}
                  <span>{g.title}</span>
                  <span className="n">{g.steps.length}</span>
                </button>
              </h2>
              {open ? <ul className="rows" style={{ listStyle: "none", margin: 0, padding: 0 }}>{g.steps.map((s) => (<Row key={s.id} step={s} />))}</ul> : null}
            </section>
          );
        })}
        {app.asking === 0 ? <OtherSessions /> : null}
        {app.attention === 0 && app.view.tab === "all" && app.view.group === "state" && app.steps.length > 0 ? (
          <p className="p-3 text-(length:--text) text-muted">Nothing needs you. Agents will ask here.</p>
        ) : null}
      </div>
      {narrow ? strip : null}
    </Gate>
  );
}
