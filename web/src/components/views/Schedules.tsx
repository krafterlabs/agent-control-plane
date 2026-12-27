import { useCallback, useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { apiGet } from "@/lib/api/client";
import { isRecord } from "@/lib/api/guards";
import { stamp } from "@/lib/format";

type Schedule = { name: string; role: string; every: string; next: string; error?: string };

export function SchedulesCard() {
  const app = useApp();
  const [rows, setRows] = useState<Schedule[]>([]);
  const [failed, setFailed] = useState(false);
  const load = useCallback(async () => {
    try {
      const body = await apiGet("/api/schedules");
      setFailed(false);
      setRows(Array.isArray(body) ? body.filter((r): r is Schedule => isRecord(r) && typeof r.name === "string") : []);
    } catch {
      setFailed(true);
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
      {failed ? <p role="alert">Could not read the schedules. <button type="button" className="btn sm" onClick={() => void load()}>Try again</button></p> : null}
      {!failed && rows.length === 0 ? <p className="muted">None. Choose Repeat when you make a ticket.</p> : null}
      {rows.map((s) => (
        <div className="setting" key={s.name}>
          <span>{s.name}</span>
          <span className="muted">{s.role} · every {s.every.replace(/(?<=[hm])0[ms](0s)?$/, "")} · next {stamp(Date.parse(s.next), Date.now())}</span>
          <button type="button" className="btn sm" disabled={!app.canAct || app.busy} onClick={() => void remove(s.name)} aria-label={`Remove schedule ${s.name}`}>Remove</button>
          {s.error ? <b role="alert" className="col-span-full">Last run failed: {s.error}</b> : null}
        </div>
      ))}
    </section>
  );
}
