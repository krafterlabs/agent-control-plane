import { useCallback, useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { apiGet } from "@/lib/api/client";
import { encodeSetting, filterSections, settingSections, type SettingRow, type SettingSection } from "@/lib/domain/settings";

export function SettingsView() {
  const [sections, setSections] = useState<SettingSection[] | null>(null);
  const [error, setError] = useState("");
  const [query, setQuery] = useState("");
  const load = useCallback(async () => {
    try {
      setSections(settingSections(await apiGet("/api/config")));
      setError("");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not read the settings.");
    }
  }, []);
  useEffect(() => void load(), [load]);
  const app = useApp();
  if (error) return <p role="alert">{error} <button type="button" className="btn sm" onClick={() => void load()}>Try again</button></p>;
  if (!sections) return <p className="muted">Loading settings…</p>;
  const shown = filterSections(sections, query);
  return (
    <div className="flex max-w-3xl flex-col gap-4 text-(length:--text)">
      <p className="muted">{app.canAct ? "Saved to config.yml and used by the next ticket. Provider commands are edited with acp config edit." : "Read only. Run acp dashboard --actions to change settings."}</p>
      <input type="search" className="field" placeholder="Find a setting" aria-label="Find a setting" value={query} onChange={(e) => setQuery(e.target.value)} />
      {shown.length === 0 ? <p className="muted">No setting matches.</p> : null}
      {shown.map((s) => (
        <details key={`${s.title}:${query !== ""}`} open={query !== "" || s.title === "General" || s.title === "Providers"}>
          <summary className="ghead">{s.title}<span className="n">{s.rows.length}</span></summary>
          {s.rows.map((r) => <Setting key={`${r.key}=${r.value}`} row={r} saved={load} />)}
        </details>
      ))}
    </div>
  );
}

function Setting({ row, saved }: { row: SettingRow; saved: () => Promise<void> }) {
  const app = useApp();
  const [draft, setDraft] = useState(row.value);
  const locked = !app.canAct || app.busy;
  const save = async (next: string) => {
    if (row.kind === "number" && next.trim() === "") return;
    if (await app.act({ action: "setting", key: row.key, value: encodeSetting(row, next) }, `Saved ${row.label}`)) await saved();
  };
  const field = { className: "field", value: draft, disabled: locked, "aria-label": row.label };
  return (
    <form className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_5rem] items-center gap-3 px-3 py-1" onSubmit={(e) => { e.preventDefault(); void save(draft); }}>
      <span>{row.label}</span>
      {row.kind === "bool" ? (
        <input type="checkbox" className="justify-self-start" aria-label={row.label} checked={draft === "true"} disabled={locked} onChange={(e) => void save(String(e.target.checked))} />
      ) : row.choices ? (
        <select {...field} onChange={(e) => setDraft(e.target.value)}>{row.choices.map((c) => <option key={c} value={c}>{c}</option>)}</select>
      ) : (
        <input {...field} type={row.kind === "number" ? "number" : "text"} placeholder={row.kind === "list" ? "comma separated" : undefined} onChange={(e) => setDraft(e.target.value)} />
      )}
      {draft !== row.value && row.kind !== "bool" ? <button type="submit" className="btn sm primary" disabled={locked}>Save</button> : <span />}
    </form>
  );
}
