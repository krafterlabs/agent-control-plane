import { useCallback, useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { apiGet } from "@/lib/api/client";
import { isRecord } from "@/lib/api/guards";
import { stamp } from "@/lib/format";

type Schedule = { name: string; role: string; every: string; next: string; error?: string };

export function SchedulesCard() {
  const app = useApp();
  const [rows, setRows] = useState<Schedule[]>([]);
  const load = useCallback(async () => {
    try {
      const body = await apiGet("/api/schedules");
      setRows(Array.isArray(body) ? body.filter((r): r is Schedule => isRecord(r) && typeof r.name === "string") : []);
    } catch {
      setRows([]);
    }
  }, []);
  useEffect(() => void load(), [load]);
  const remove = async (name: string) => {
    if (!window.confirm(`Stop repeating ${name}?`)) return;
    if (await app.act({ action: "schedule-remove", name }, `Removed schedule ${name}`)) await load();
  };
  return (
    <section className="tile" aria-labelledby="t-schedules">
      <h2 id="t-schedules">Recurring tickets<span className="cap">{rows.length}</span></h2>
      {rows.length === 0 ? <p className="muted">None. Choose Repeat when you make a ticket.</p> : null}
      {rows.map((s) => (
        <div className="setting" key={s.name}>
          <span>{s.name}</span>
          <span className="muted truncate">{s.role} · every {s.every.replace(/(?<=[hm])0[ms](0s)?$/, "")} · next {stamp(Date.parse(s.next), Date.now())}{s.error ? <b role="alert" className="block whitespace-normal">Last run failed: {s.error}</b> : null}</span>
          <button type="button" className="btn sm" disabled={!app.canAct || app.busy} onClick={() => void remove(s.name)} aria-label={`Remove schedule ${s.name}`}>Remove</button>
        </div>
      ))}
    </section>
  );
}
