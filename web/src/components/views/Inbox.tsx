import { useApp } from "@/app/AppContext";
import { ProviderMark, StateChip, StateGlyph } from "@/components/glyphs";
import { RadioMenu } from "@/components/Menu";
import { Gate } from "@/components/views/Gate";
import { QuotaTile, QueueTile } from "@/components/views/Strip";
import { quotaByProvider, quotaLevel } from "@/lib/domain/quota";
import { STATE_WORD, STEP_STATES, type Step } from "@/lib/domain/steps";
import { GROUP_LABELS, GROUP_TITLES, isDefaultView, isFiltered, SORT_LABELS, type GroupBy, type SortKey } from "@/lib/domain/view";
import { duration } from "@/lib/format";

function latest(step: Step): string {
  if (step.reason) return step.reason;
  if (step.activity) return step.activity.state;
  return STATE_WORD[step.state];
}

function Row({ step }: { step: Step }) {
  const app = useApp();
  const actions = app.actionsFor(step).filter((a) => a.primary && step.state !== "running");
  const off = app.health === "disconnected";
  return (
    <li className="irow" data-s={step.state} data-selected={app.selectedId === step.id} onClick={() => app.select(step.id)}>
      <StateGlyph state={step.state} />
      <button type="button" className="id btn quiet sm mono" style={{ justifyContent: "flex-start", padding: 0 }} onClick={(e) => { e.stopPropagation(); app.select(step.id); }} aria-label={`${step.id}, ${STATE_WORD[step.state]}. Open details`}>{step.id}</button>
      <span className="what">{latest(step)}</span>
      <ProviderMark family={step.provider} />
      <span className="took">{step.elapsedMs !== null ? duration(step.elapsedMs) : ""}</span>
      <span className="acts">
        {actions.map((a) => (
          <button key={a.kind} type="button" className={`btn sm ${a.kind === "fail" ? "danger" : "primary"}`} disabled={off} title={off ? "Lost connection to ACP" : undefined} onClick={(e) => { e.stopPropagation(); app.ask(step, a); }}>{a.label}</button>
        ))}
      </span>
    </li>
  );
}

function FilterBar() {
  const app = useApp();
  const v = app.view;
  const families = [...new Set(app.steps.map((s) => s.provider))].sort();
  const tabs = [{ key: "all", label: "All", n: app.steps.length }, ...STEP_STATES.filter((s) => app.counts[s] > 0 || v.tab === s).map((s) => ({ key: s, label: GROUP_TITLES[s], n: app.counts[s] }))];
  return (
    <div className="filter-bar">
      <div className="subbar">
        <div className="tabs" role="tablist" aria-label="State">
          {tabs.map((t) => (
            <button key={t.key} type="button" role="tab" className="tab" aria-selected={v.tab === t.key} onClick={() => app.setView({ tab: t.key as typeof v.tab })}>{t.label} <span className="n">{t.n}</span></button>
          ))}
        </div>
        <RadioMenu label="Provider" value={v.provider ?? ""} display={v.provider ?? "All"} options={[{ value: "", label: "All providers" }, ...families.map((f) => ({ value: f, label: f, count: app.steps.filter((s) => s.provider === f).length }))]} onChange={(x) => app.setView({ provider: x || null })} />
        <RadioMenu label="Sort" value={v.sort} display={SORT_LABELS[v.sort]} options={(Object.keys(SORT_LABELS) as SortKey[]).map((k) => ({ value: k, label: SORT_LABELS[k] }))} onChange={(x) => app.setView({ sort: x as SortKey })} />
        <button type="button" className="btn icon" aria-label={`Direction: ${v.dir === "asc" ? "ascending" : "descending"}`} title="Reverse sort direction" onClick={() => app.setView({ dir: v.dir === "asc" ? "desc" : "asc" })}>{v.dir === "asc" ? "↑" : "↓"}</button>
        <RadioMenu label="Group" value={v.group} display={GROUP_LABELS[v.group]} options={(Object.keys(GROUP_LABELS) as GroupBy[]).map((k) => ({ value: k, label: GROUP_LABELS[k] }))} onChange={(x) => app.setView({ group: x as GroupBy })} />
        <div className="search"><input className="field" type="search" aria-label="Search step ids" placeholder="Search step id" value={v.query} onChange={(e) => app.setView({ query: e.target.value })} /></div>
        {!isDefaultView(v) ? <button type="button" className="btn quiet" onClick={app.clearView}>Clear</button> : null}
      </div>
    </div>
  );
}

export function FilterTags() {
  const app = useApp();
  const v = app.view;
  if (!isFiltered(v)) return null;
  const shown = app.groups.reduce((n, g) => n + g.steps.length, 0);
  const tag = (text: string, clear: () => void) => (
    <button key={text} type="button" className="btn sm" onClick={clear} aria-label={`Remove filter ${text}`}>{text} ✕</button>
  );
  return (
    <div className="tags" role="status">
      <span>{shown} of {app.steps.length} steps</span>
      {v.tab !== "all" ? tag(STATE_WORD[v.tab], () => app.setView({ tab: "all" })) : null}
      {v.provider ? tag(v.provider, () => app.setView({ provider: null })) : null}
      {v.query.trim() ? tag(`“${v.query.trim()}”`, () => app.setView({ query: "" })) : null}
    </div>
  );
}

export function InboxView() {
  const app = useApp();
  const high = quotaByProvider(app.snapshot.state?.quota ?? []).filter((q) => q.weekly !== null && quotaLevel(q.weekly, q.ceiling) !== "under");
  const total = app.groups.reduce((n, g) => n + g.steps.length, 0);
  return (
    <Gate needsSteps>
      {high.length > 0 ? (
        <div className="banner warn" role="status" style={{ margin: "0 0 var(--space-4)" }}>
          <span className="g w" aria-hidden="true">▲</span>
          <span>{high.map((h) => (quotaLevel(h.weekly ?? 0, h.ceiling) === "past" ? `${h.provider} is at ${h.weekly}%, past its ceiling of ${h.ceiling}%. New ${h.provider} work waits.` : `${h.provider} is at ${h.weekly}%${h.ceiling !== null ? `, near its ceiling of ${h.ceiling}%` : ", over the 70% warning line"}.`)).join(" ")}</span>
        </div>
      ) : null}
      <div className="strip"><QuotaTile /><QueueTile /></div>
      <FilterBar />
      <FilterTags />
      <div onPointerEnter={() => app.pinList(true)} onPointerLeave={() => app.pinList(false)} onFocus={() => app.pinList(true)} onBlur={() => app.pinList(false)}>
        {total === 0 ? <p className="empty-group">No step matches these filters. <button type="button" className="btn sm" onClick={app.clearView}>Clear filters</button></p> : null}
        {app.groups.map((g) => {
          const open = !app.folded.includes(g.key);
          return (
            <section key={g.key} className="group" aria-labelledby={`g-${g.key}`}>
              <h2 style={{ margin: 0, fontSize: "inherit" }}>
                <button id={`g-${g.key}`} type="button" className="ghead" aria-expanded={open} onClick={() => app.toggleFold(g.key)}>
                  <span className="chev" aria-hidden="true">▸</span>
                  {g.state ? <StateChip state={g.state} /> : null}
                  {g.state ? null : <span>{g.title}</span>}
                  <span className="muted">{g.steps.length}</span>
                </button>
              </h2>
              {open ? <ul className="rows" style={{ listStyle: "none", margin: 0, padding: 0 }}>{g.steps.map((s) => (<Row key={s.id} step={s} />))}</ul> : null}
            </section>
          );
        })}
        {app.counts.needs === 0 && app.view.tab === "all" && app.view.group === "state" && app.steps.length > 0 ? (
          <p className="empty-group">Nothing needs you. Agents will ask here.</p>
        ) : null}
      </div>
    </Gate>
  );
}
