import { familiesOf } from "@/lib/domain/providers";
import { useApp } from "@/app/AppContext";
import { Icon } from "@/components/icons";
import { RadioMenu } from "@/components/Menu";
import { STATE_WORD, STEP_STATES } from "@/lib/domain/steps";
import { GROUP_LABELS, GROUP_TITLES, isDefaultView, isFiltered, SORT_LABELS, type GroupBy, type SortKey } from "@/lib/domain/view";

export function FilterBar({ full }: { full: boolean }) {
  const app = useApp();
  if (app.health === "error" || (app.health !== "loading" && app.steps.length === 0)) return null;
  const v = app.view;
  const families = familiesOf(app.steps.map((s) => s.provider));
  const tabs = [
    ...STEP_STATES.filter((s) => app.counts[s] > 0 || v.tab === s).map((s) => ({ key: s, label: GROUP_TITLES[s], n: app.counts[s] })),
    { key: "all", label: "All", n: app.steps.length },
  ];
  return (
    <div className="subbar" role="toolbar" aria-label="Filter tickets">
      <div className="tabs" role="group" aria-label="State">
        {tabs.map((t) => (
          <button key={t.key} type="button" className="tab" aria-pressed={v.tab === t.key} onClick={(e) => { if (t.n === 0) (e.currentTarget.parentElement?.lastElementChild as HTMLElement | null)?.focus(); app.setView({ tab: v.tab === t.key ? "all" : (t.key as typeof v.tab) }); }}>{t.label} <span className="n">{t.n}</span></button>
        ))}
      </div>
      <div className="sp">
        <RadioMenu label="Provider" value={v.provider ?? ""} display={v.provider ?? "All"} options={[{ value: "", label: "All providers" }, ...families.map((f) => ({ value: f, label: f, count: app.steps.filter((s) => s.provider === f).length }))]} onChange={(x) => app.setView({ provider: x || null })} />
        {full ? (
          <>
            <RadioMenu label="Sort" value={v.sort} display={SORT_LABELS[v.sort]} options={(Object.keys(SORT_LABELS) as SortKey[]).map((k) => ({ value: k, label: SORT_LABELS[k] }))} onChange={(x) => app.setView({ sort: x as SortKey })} />
            <button type="button" className="btn icon quiet" aria-label={`Direction: ${v.dir === "asc" ? "ascending" : "descending"}`} title="Reverse sort direction" onClick={() => app.setView({ dir: v.dir === "asc" ? "desc" : "asc" })}><Icon name={v.dir === "asc" ? "up" : "down"} /></button>
            <RadioMenu label="Group" value={v.group} display={GROUP_LABELS[v.group]} options={(Object.keys(GROUP_LABELS) as GroupBy[]).map((k) => ({ value: k, label: GROUP_LABELS[k] }))} onChange={(x) => app.setView({ group: x as GroupBy })} />
          </>
        ) : null}
        <input className="field search" type="search" aria-label="Search ticket names and ids" placeholder="Filter by name or id" value={v.query} onChange={(e) => app.setView({ query: e.target.value })} />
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
    <button key={text} type="button" className="btn sm" onClick={clear} aria-label={`Remove filter ${text}`}>{text} <Icon name="close" /></button>
  );
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2 text-xs text-muted" role="status">
      <span>{shown} of {app.steps.length} tickets</span>
      {v.tab !== "all" ? tag(STATE_WORD[v.tab], () => app.setView({ tab: "all" })) : null}
      {v.provider ? tag(v.provider, () => app.setView({ provider: null })) : null}
      {v.query.trim() ? tag(`“${v.query.trim()}”`, () => app.setView({ query: "" })) : null}
    </div>
  );
}
