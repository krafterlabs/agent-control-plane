import { useState, type FormEvent } from "react";
import { useApp } from "@/app/AppContext";

export function ProfilesCard({ providers, profiles, saved }: { providers: string[]; profiles: string[]; saved: () => Promise<void> }) {
  const app = useApp();
  const [name, setName] = useState("");
  const [provider, setProvider] = useState("");
  const [model, setModel] = useState("");
  const [access, setAccess] = useState("read_only");
  const [doomed, setDoomed] = useState("");
  if (!app.canAct) return null;
  const add = async (e: FormEvent) => {
    e.preventDefault();
    if (profiles.includes(name)) {
      app.toast(`Profile ${name} exists. Change it under Profiles above.`, "warn");
      return;
    }
    const value = JSON.stringify({ provider: provider || providers[0], model, access, weekly_ceiling_pct: 70 });
    if (await app.act({ action: "setting", key: `profiles::${name}`, value }, `Added profile ${name}`)) {
      setName("");
      setModel("");
      await saved();
    }
  };
  const remove = async (e: FormEvent) => {
    e.preventDefault();
    if (doomed && (await app.act({ action: "unset", key: `profiles::${doomed}` }, `Removed profile ${doomed}`))) {
      setDoomed("");
      await saved();
    }
  };
  return (
    <section className="tile" aria-labelledby="t-profiles">
      <h2 id="t-profiles">Add or remove a profile</h2>
      <form className="setting-form" onSubmit={(e) => void add(e)}>
        <input className="field" placeholder="New profile name" aria-label="New profile name" pattern="[a-z0-9_.\-]+" title="Lowercase letters, numbers, dot, dash or underscore" value={name} onChange={(e) => setName(e.target.value)} required />
        <select className="field" aria-label="New profile provider" value={provider} onChange={(e) => setProvider(e.target.value)}>
          {providers.map((p) => <option key={p} value={p}>{p}</option>)}
        </select>
        <input className="field" placeholder="Model (empty only for codex)" aria-label="New profile model" value={model} onChange={(e) => setModel(e.target.value)} />
        <select className="field" aria-label="New profile access" value={access} onChange={(e) => setAccess(e.target.value)}>
          <option value="read_only">read_only</option>
          <option value="scoped_write">scoped_write</option>
        </select>
        <button type="submit" className="btn sm primary" disabled={app.busy}>Add profile</button>
      </form>
      <form className="setting-form" onSubmit={(e) => void remove(e)}>
        <select className="field" aria-label="Profile to remove" value={doomed} onChange={(e) => setDoomed(e.target.value)}>
          <option value="">Profile to remove</option>
          {profiles.map((p) => <option key={p} value={p}>{p}</option>)}
        </select>
        <button type="submit" className="btn sm" disabled={app.busy || !doomed}>Remove profile</button>
      </form>
    </section>
  );
}
