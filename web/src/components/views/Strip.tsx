import { useApp } from "@/app/AppContext";
import { STALE_AFTER_MS } from "@/app/constants";
import { providerGlyph } from "@/lib/domain/providers";
import { LEVEL_WORD, quotaByProvider, quotaLevel, type QuotaLevel } from "@/lib/domain/quota";
import { providerFamily } from "@/lib/domain/steps";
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
  const rows = quotaByProvider(app.snapshot.state?.quota ?? []);
  const families = rows.map((r) => providerFamily(r.provider));
  const stale = app.lastDataAt !== null && app.now - app.lastDataAt > STALE_AFTER_MS;
  return (
    <section className={`tile${wide ? " wide" : ""}`} aria-labelledby="t-quota">
      <h2 id="t-quota">Weekly quota</h2>
      {rows.length === 0 ? <p className="muted" style={{ margin: 0 }}>ACP has not recorded any provider quota yet.</p> : (
        <div className="meters">
          {rows.map((r) => r.weekly === null ? null : <Meter key={r.provider} label={r.provider} glyph={providerGlyph(providerFamily(r.provider), families)} percent={r.weekly} ceiling={r.ceiling} />)}
        </div>
      )}
      <div className={`foot-note${stale ? " stale" : ""}`}>{stale && app.lastDataAt ? `▲ Updated ${ago(app.lastDataAt, app.now)}` : (rows.some((r) => r.ceiling !== null) ? "The line on a bar is that provider's ceiling." : "No ceiling is configured, so the warning starts at 70%.")}</div>
    </section>
  );
}

export function QueueTile() {
  const app = useApp();
  const q = app.steps.filter((s) => s.state === "queued");
  return (
    <section className="tile" aria-labelledby="t-queue">
      <h2 id="t-queue">Queue</h2>
      <div className="big">{q.length}</div>
      <div className="foot-note">{q.length === 0 ? "Nothing is waiting." : `${q.filter((s) => s.deps.length > 0).length} wait on another step.`}</div>
    </section>
  );
}
