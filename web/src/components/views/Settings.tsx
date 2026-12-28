import { useCallback, useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { AppearanceCard } from "@/components/views/Appearance";
import { ProfilesCard } from "@/components/views/Profiles";
import { SchedulesCard } from "@/components/views/Schedules";
import { RolesCard } from "@/components/views/Roles";
import { apiGet } from "@/lib/api/client";
import { isRecord } from "@/lib/api/guards";
import { encodeSetting, filterSections, settingSections, type SettingRow, type SettingSection } from "@/lib/domain/settings";

export function SettingsView() {
  const [sections, setSections] = useState<SettingSection[] | null>(null);
  const [error, setError] = useState("");
  const [names, setNames] = useState<{ providers: string[]; profiles: string[] }>({ providers: [], profiles: [] });
  const [query, setQuery] = useState("");
  const load = useCallback(async () => {
    try {
      const config = await apiGet("/api/config");
      const keys = (field: string) => (isRecord(config) && isRecord(config[field]) ? Object.keys(config[field]).sort() : []);
      setNames({ providers: keys("providers"), profiles: keys("profiles") });
      setSections(settingSections(config));
      setError("");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Could not read the settings.");
    }
  }, []);
  useEffect(() => void load(), [load]);
  const app = useApp();
  const shown = filterSections(sections ?? [], query);
  return (
    <div className="flex flex-col gap-4 text-(length:--text)">
      {query === "" ? <AppearanceCard /> : null}
      {error ? <p role="alert">{error} <button type="button" className="btn sm" onClick={() => void load()}>Try again</button></p> : null}
      {!sections && !error ? <p className="muted">Loading settings…</p> : null}
      {sections ? (
        <>
          <p className="muted">{app.canAct ? "Saved to config.yml and used by the next ticket. Provider commands are edited with acp config edit." : "Read only. Run acp dashboard --actions to change settings."}</p>
          {query === "" ? (
            <nav className="flex flex-wrap gap-2" aria-label="Settings sections">
              {[...shown.map((s) => [s.title, `set-${s.title}`] as const), ["Recurring tickets", "t-schedules"] as const, ["Roles", "t-roles"] as const].map(([title, id]) => (
                <button key={id} type="button" className="btn sm" onClick={() => jump(id)}>{title}</button>
              ))}
            </nav>
          ) : null}
          <input type="search" className="field" placeholder="Find a setting" aria-label="Find a setting" value={query} onChange={(e) => setQuery(e.target.value)} />
          {shown.length === 0 ? <p className="muted">No setting matches.</p> : null}
          {shown.map((s) => (
            <details className="tile" key={`${s.title}:${query !== ""}`} id={`set-${s.title}`} open={query !== "" || s.title === "General"}>
              <summary><h2>{s.title}<span className="cap">{s.rows.length}</span></h2></summary>
              {grouped(s).map(([name, rows]) => (
                <div key={name}>
                  {name ? <h3 className="setting-group">{name}</h3> : null}
                  {rows.map((r) => <Setting key={`${r.key}=${r.value}`} row={r} name={name ? r.label.slice(name.length + 3) : r.label} saved={load} />)}
                </div>
              ))}
            </details>
          ))}
        </>
      ) : null}
      {query === "" ? <SchedulesCard /> : null}
      {query === "" ? <RolesCard /> : null}
      {query === "" && sections ? <ProfilesCard providers={names.providers} profiles={names.profiles} saved={load} /> : null}
    </div>
  );
}

function grouped({ title, rows }: SettingSection): [string, SettingRow[]][] {
  const groups = new Map<string, SettingRow[]>();
  for (const row of rows) {
    const name = title !== "General" && title !== "Advanced" && row.label.includes(" · ") ? row.label.split(" · ")[0]! : "";
    groups.set(name, [...(groups.get(name) ?? []), row]);
  }
  return [...groups];
}

function jump(id: string) {
  const el = document.getElementById(id);
  if (el instanceof HTMLDetailsElement) el.open = true;
  el?.scrollIntoView?.();
}

function Setting({ row, name, saved }: { row: SettingRow; name: string; saved: () => Promise<void> }) {
  const app = useApp();
  const [draft, setDraft] = useState(row.value);
  const locked = !app.canAct || app.busy;
  const save = async (next: string) => {
    if (row.kind === "number" && next.trim() === "") return;
    if (await app.act({ action: "setting", key: row.key, value: encodeSetting(row, next) }, `Saved ${row.label}`)) await saved();
  };
  const field = { className: "field", value: draft, disabled: locked, "aria-label": row.label };
  return (
    <form className="setting" onSubmit={(e) => { e.preventDefault(); void save(draft); }}>
      <span>{name}</span>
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
