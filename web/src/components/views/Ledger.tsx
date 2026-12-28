import { useMemo, useState } from "react";
import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { ProviderMark, StateChip } from "@/components/glyphs";
import { Gate } from "@/components/views/Gate";
import { FilterTags } from "@/components/FilterBar";
import { matches, sortSteps } from "@/lib/domain/view";
import { activityWords, elapsedMs, type Step, labelOf, stepLabel } from "@/lib/domain/steps";
import {  duration, stamp } from "@/lib/format";

type Col = "id" | "role" | "provider" | "state" | "started" | "ended" | "took";

const COLS: { key: Col; label: string; narrow?: boolean }[] = [
  { key: "id", label: "Ticket" },
  { key: "role", label: "Role", narrow: true },
  { key: "provider", label: "Provider", narrow: true },
  { key: "state", label: "State" },
  { key: "started", label: "Started" },
  { key: "ended", label: "Ended", narrow: true },
  { key: "took", label: "Took" },
];

function quotaWords(detail: string, provider = ""): string {
  return `— ${provider} ${detail.replace(/^seven_day /, "weekly use ").replace(">= weekly", "reached the weekly")}`;
}

function value(s: Step, c: Col, now: number): string | number {
  switch (c) {
    case "id": return stepLabel(s);
    case "role": return s.role;
    case "provider": return s.provider;
    case "state": return s.state;
    case "started": return s.startedAt ?? Number.POSITIVE_INFINITY;
    case "ended": return s.endedAt ?? Number.POSITIVE_INFINITY;
    case "took": return elapsedMs(s, now) ?? -1;
  }
}

export function LedgerView() {
  const app = useApp();
  const now = useNow();
  const [sort, setSort] = useState<{ col: Col; dir: 1 | -1 }>({ col: "id", dir: 1 });
  const rows = useMemo(() => {
    const base = sortSteps(app.steps.filter((s) => matches(s, app.view)), { sort: "id", dir: "asc" });
    return [...base].sort((a, b) => {
      const x = value(a, sort.col, now);
      const y = value(b, sort.col, now);
      const r = typeof x === "number" && typeof y === "number" ? (x < y ? -1 : x > y ? 1 : 0) : String(x).localeCompare(String(y));
      return r === 0 ? a.id.localeCompare(b.id) : r * sort.dir;
    });
  }, [app.steps, app.view, sort, now]);
  const events = app.snapshot.events.filter((e) => {
    if (e.kind === "state" && !e.from) return false;
    const s = app.steps.find((x) => x.id === e.ticket);
    return s === undefined || matches(s, app.view);
  });
  return (
    <Gate needsSteps>
      <FilterTags />
      <div className="overflow-x-auto">
        <table className="table">
          <caption className="sr-only">Every ticket. Click a column heading to sort.</caption>
          <thead>
            <tr>
              {COLS.map((c) => (
                <th key={c.key} className={c.narrow ? "hide-narrow" : undefined} aria-sort={sort.col === c.key ? (sort.dir === 1 ? "ascending" : "descending") : "none"}>
                  <button type="button" onClick={() => setSort((p) => ({ col: c.key, dir: p.col === c.key ? (p.dir === 1 ? -1 : 1) : 1 }))}>{c.label}{sort.col === c.key ? (sort.dir === 1 ? " ↑" : " ↓") : ""}</button>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((s) => (
              <tr key={s.id} data-selected={app.selectedId === s.id} onClick={() => app.select(s.id)}>
                <td><button type="button" className="btn quiet sm mono name" style={{ padding: 0 }} onClick={(e) => { e.stopPropagation(); app.select(s.id); }}>{stepLabel(s)}</button></td>
                <td className="hide-narrow">{s.role}</td>
                <td className="hide-narrow"><ProviderMark family={s.provider} /></td>
                <td><StateChip state={s.state} /></td>
                <td className="mono">{s.startedAt !== null ? stamp(s.startedAt, now) : ""}</td>
                <td className="mono hide-narrow">{s.endedAt !== null ? stamp(s.endedAt, now) : ""}</td>
                <td>{duration(elapsedMs(s, now))}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {rows.length === 0 ? <p className="p-3 text-(length:--text) text-muted">No ticket matches these filters.</p> : null}
      </div>
      <h2 className="mt-6 mb-3 text-md">What happened</h2>
      {events.length === 0 ? <p className="muted">No events since this page opened. New changes will appear here.</p> : (
        <ol>
          {[...events].sort((a, b) => Date.parse(b.time) - Date.parse(a.time)).slice(0, 80).map((e, i) => (
            <li key={`${e.time}-${e.ticket}-${i}`} className="grid grid-cols-[6.5rem_minmax(0,1fr)] gap-3 border-b-[0.0625rem] border-line py-2 text-(length:--text)">
              <time className="font-mono text-xs text-muted">{stamp(Date.parse(e.time), now)}</time>
              <span><span className="mono">{labelOf(app.steps, e.ticket)}</span> {e.kind === "new" ? `was created as ${e.to}` : e.kind === "stalled" ? "stalled" : e.kind === "quota" ? quotaWords(e.to, app.steps.find((s) => s.id === e.ticket)?.provider) : e.kind === "done" ? "finished" : e.kind === "activity" ? `is ${activityWords(e.to)}` : `${e.from} to ${e.to}`}</span>
            </li>
          ))}
        </ol>
      )}
    </Gate>
  );
}
