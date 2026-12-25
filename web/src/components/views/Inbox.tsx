import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { ProviderMark, StateGlyph } from "@/components/glyphs";
import { FilterTags } from "@/components/FilterBar";
import { Icon } from "@/components/icons";
import { Gate } from "@/components/views/Gate";
import { QuotaTile, QueueTile } from "@/components/views/Strip";
import { quotaByProvider, quotaLevel } from "@/lib/domain/quota";
import { elapsedMs, STATE_WORD, type Step, stepLabel } from "@/lib/domain/steps";
import { duration } from "@/lib/format";
import { buttonTone } from "@/lib/domain/actions";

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

function latest(step: Step): string {
  if (step.reason) return step.reason;
  if (step.review) return step.review === "pass" ? "Review passed" : "Review failed";
  if (step.activity && step.activity.state !== "unknown") return step.activity.state;
  return step.role;
}

function Row({ step }: { step: Step }) {
  const app = useApp();
  const now = useNow();
  const actions = app.actionsFor(step).filter((a) => a.primary && step.state !== "running");
  const off = app.health === "disconnected";
  return (
    <li className="irow" data-s={step.state} data-selected={app.selectedId === step.id} onClick={() => app.select(step.id)}>
      <StateGlyph state={step.state} />
      <button type="button" className="id btn quiet sm mono" style={{ justifyContent: "flex-start", padding: 0 }} onClick={(e) => { e.stopPropagation(); app.select(step.id); }} aria-label={`${stepLabel(step)}, ${STATE_WORD[step.state]}. Open details`}>{stepLabel(step)}</button>
      <span className="what">{latest(step)}</span>
      <ProviderMark family={step.provider} />
      <span className="took">{duration(elapsedMs(step, now))}</span>
      <span className="acts">
        {actions.map((a) => (
          <button key={a.kind} type="button" className={`btn sm ${buttonTone(a)}`} disabled={off} title={off ? "Lost connection to ACP" : undefined} onClick={(e) => { e.stopPropagation(); app.ask(step, a); }}>{a.label}</button>
        ))}
      </span>
    </li>
  );
}

export function InboxView() {
  const app = useApp();
  const high = quotaByProvider(app.snapshot.state?.quota ?? []).filter((q) => q.weekly !== null && quotaLevel(q.weekly, q.ceiling) !== "under");
  const total = app.groups.reduce((n, g) => n + g.steps.length, 0);
  const power = app.snapshot.state?.power;
  return (
    <Gate needsSteps>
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
      <div className="strip"><QuotaTile /><QueueTile /></div>
      <FilterTags />
      <div onPointerEnter={() => app.pinList(true)} onPointerLeave={() => app.pinList(false)} onFocus={() => app.pinList(true)} onBlur={() => app.pinList(false)}>
        {total === 0 ? <p className="p-3 text-(length:--text) text-muted">No step matches these filters. <button type="button" className="btn sm" onClick={app.clearView}>Clear filters</button></p> : null}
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
        {app.counts.needs + app.counts.blocked === 0 && app.view.tab === "all" && app.view.group === "state" && app.steps.length > 0 ? (
          <p className="p-3 text-(length:--text) text-muted">Nothing needs you. Agents will ask here.</p>
        ) : null}
      </div>
    </Gate>
  );
}
