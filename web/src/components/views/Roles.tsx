import { useCallback, useEffect, useState, type FormEvent } from "react";
import { useApp } from "@/app/AppContext";
import { apiGet } from "@/lib/api/client";
import { isRecord } from "@/lib/api/guards";

type Role = { name: string; access: string; source: string; description: string };

export function RolesCard() {
  const app = useApp();
  const [roles, setRoles] = useState<Role[]>([]);
  const [failed, setFailed] = useState(false);
  const [form, setForm] = useState({ name: "", access: "read", description: "", text: "" });
  const load = useCallback(async () => {
    try {
      const body = await apiGet("/api/roles");
      setFailed(false);
      setRoles(Array.isArray(body) ? body.filter((r): r is Role => isRecord(r) && typeof r.name === "string") : []);
    } catch {
      setFailed(true);
    }
  }, []);
  useEffect(() => void load(), [load]);
  const locked = !app.canAct || app.busy;
  const add = async (e: FormEvent) => {
    e.preventDefault();
    if (roles.some((r) => r.name === form.name)) {
      app.toast(`Role ${form.name} exists already.`, "warn");
      return;
    }
    if (await app.act({ action: "role-add", ...form }, `Added role ${form.name}`)) {
      setForm({ name: "", access: "read", description: "", text: "" });
      await load();
    }
  };
  const remove = async (name: string) => {
    if (!window.confirm(`Remove the role ${name}? Restore it with: acp roles restore ${name}`)) return;
    if (await app.act({ action: "role-remove", name }, `Removed role ${name}`)) await load();
  };
  return (
    <section className="tile" aria-labelledby="t-roles">
      <h2 id="t-roles">Roles<span className="cap">{roles.length}</span></h2>
      {failed ? <p role="alert">Could not read the roles. <button type="button" className="btn sm" onClick={() => void load()}>Try again</button></p> : null}
      {roles.map((r) => (
        <div className="setting" key={r.name}>
          <span>{r.name}</span>
          <span className="muted truncate" title={r.description}>{r.access} · {r.description}</span>
          <button type="button" className="btn sm" disabled={locked} onClick={() => void remove(r.name)} aria-label={`Remove role ${r.name}`}>Remove</button>
        </div>
      ))}
      {app.canAct ? (
        <form className="setting-form" onSubmit={(e) => void add(e)}>
          <input className="field" placeholder="New role name" aria-label="New role name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
          <select className="field" aria-label="New role access" value={form.access} onChange={(e) => setForm({ ...form, access: e.target.value })}>
            <option value="read">read</option>
            <option value="write">write</option>
          </select>
          <input className="field" placeholder="One-line description" aria-label="New role description" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} required />
          <textarea className="field" rows={3} placeholder="Instructions for the agent" aria-label="New role instructions" value={form.text} onChange={(e) => setForm({ ...form, text: e.target.value })} required />
          <button type="submit" className="btn sm primary" disabled={locked}>Add role</button>
        </form>
      ) : null}
    </section>
  );
}
