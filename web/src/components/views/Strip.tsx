import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { STALE_AFTER_MS } from "@/app/constants";
import { providerGlyph } from "@/lib/domain/providers";
import { LEVEL_WORD, quotaByProvider, quotaLevel, type QuotaLevel } from "@/lib/domain/quota";
import { pendingDeps, providerFamily, labelOf, stepLabel } from "@/lib/domain/steps";
import { ago } from "@/lib/format";

export function Meter({ label, glyph, percent, ceiling, pool = "weekly" }: { label: string; glyph: string; percent: number; ceiling: number | null; pool?: string }) {
  const level: QuotaLevel = quotaLevel(percent, ceiling);
  return (
    <div className="meter" data-l={level}>
      <span><span className="pglyph" aria-hidden="true">{glyph}</span> {label}</span>
      <span className="track" role="meter" aria-valuemin={0} aria-valuemax={100} aria-valuenow={percent} aria-label={`${label} ${pool} use`}>
        <span className="fill" style={{ width: `${Math.min(100, percent)}%` }} />
        {ceiling !== null ? <span className="ceil" style={{ left: `${ceiling}%` }} /> : null}
      </span>
      <span className="lv">{level === "under" ? `${percent}%` : `▲ ${percent}% · ${LEVEL_WORD[level]}`}</span>
    </div>
  );
}

export function QuotaTile({ wide = true }: { wide?: boolean }) {
  const app = useApp();
  const now = useNow();
  const rows = quotaByProvider(app.snapshot.state?.quota ?? []);
  const stale = app.lastDataAt !== null && now - app.lastDataAt > STALE_AFTER_MS;
  return (
    <section className={`tile${wide ? " wide" : ""}`} aria-labelledby="t-quota">
      <h2 id="t-quota"><span>Weekly quota</span>{rows.some((r) => r.ceiling !== null) ? <span className="cap">the mark is the ceiling</span> : null}</h2>
      {rows.every((r) => r.weekly === null) ? <p className="muted" style={{ margin: 0 }}>ACP has not recorded any weekly quota yet.</p> : (
        <div className="meters">
          {rows.map((r) => r.weekly === null ? null : <Meter key={r.provider} label={r.provider} glyph={providerGlyph(providerFamily(r.provider))} percent={r.weekly} ceiling={r.ceiling} />)}
        </div>
      )}
      <div className={`foot-note${stale ? " stale" : ""}`}>{stale && app.lastDataAt ? `▲ Updated ${ago(app.lastDataAt, now)}` : (rows.some((r) => r.ceiling !== null) ? "" : "No ceiling is configured, so the warning starts at 70%.")}</div>
    </section>
  );
}

export function QueueTile() {
  const app = useApp();
  const q = app.steps.filter((s) => s.state === "queued" || s.state === "paused");
  return (
    <section className="tile" aria-labelledby="t-queue">
      <h2 id="t-queue"><span>Queue</span><span className="cap">{app.snapshot.state?.queuePaused ? "paused · " : ""}{q.length} waiting</span></h2>
      {q.length === 0 ? <p className="muted" style={{ margin: 0 }}>Nothing is waiting.</p> : (
        <ul className="qlist">
          {q.slice(0, 3).map((s) => {
            const waits = pendingDeps(s, app.steps);
            return (
              <li key={s.id}>
                <button type="button" className="btn quiet sm mono qid" onClick={() => app.select(s.id)}>{stepLabel(s)}</button>
                <span className="muted why" title={s.reason || undefined}>{waits.length > 0 ? `starts when ${waits.map((w) => labelOf(app.steps, w)).join(", ")} ${waits.length === 1 ? "reports" : "report"}` : s.reason || "ready to launch"}</span>
              </li>
            );
          })}
          {q.length > 3 ? <li className="muted">and {q.length - 3} more in Usage</li> : null}
        </ul>
      )}
    </section>
  );
}
