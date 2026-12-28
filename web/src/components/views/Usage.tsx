import { useApp } from "@/app/AppContext";
import { useNow } from "@/app/useNow";
import { RefreshQuotaButton } from "@/components/ui/RefreshQuotaButton";
import { Gate } from "@/components/views/Gate";
import { Meter, QuotaTile } from "@/components/views/Strip";
import { ProviderMark, StateGlyph } from "@/components/glyphs";
import { providerGlyph } from "@/lib/domain/providers";
import { quotaByProvider } from "@/lib/domain/quota";
import { costText, providerFamily, queueOf, stepLabel, waitText } from "@/lib/domain/steps";
import { ago } from "@/lib/format";

export function UsageView() {
  const app = useApp();
  const now = useNow();
  const quota = quotaByProvider(app.snapshot.state?.quota ?? []);
  const queued = queueOf(app.steps);
  const paused = app.snapshot.state?.queuePaused === true;
  const used = app.steps.filter((s) => s.tokens !== undefined).sort((a, b) => (b.tokens ?? 0) - (a.tokens ?? 0));
  return (
    <Gate>
      <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,21.25rem),1fr))] gap-4">
        <QuotaTile wide={false} />
        {quota.length === 0 ? null : (
          <section className="tile" aria-labelledby="t-5h">
            <h2 id="t-5h">Five-hour window</h2>
            {quota.some((q) => q.fiveHour !== null) ? (
              <div className="meters">
                {quota.map((q) => q.fiveHour === null ? null : <Meter key={q.provider} label={q.provider} glyph={providerGlyph(providerFamily(q.provider))} percent={q.fiveHour} ceiling={q.ceiling} pool="five-hour" />)}
              </div>
            ) : <p className="muted">No five-hour usage recorded.</p>}
            <div className="foot-note flex items-center justify-between gap-2"><span>Recorded {ago(Math.max(...quota.map((q) => Date.parse(q.recordedAt))), now)}</span><RefreshQuotaButton /></div>
          </section>
        )}
        {quota.some((q) => q.sonnetWeekly !== null) ? (
          <section className="tile" aria-labelledby="t-sonnet">
            <h2 id="t-sonnet">Sonnet week</h2>
            <div className="meters">
              {quota.map((q) => q.sonnetWeekly === null ? null : <Meter key={q.provider} label={`${q.provider} · Sonnet`} glyph={providerGlyph(providerFamily(q.provider))} percent={q.sonnetWeekly} ceiling={q.ceiling} />)}
            </div>
            <div className="foot-note">Counts only against Sonnet work.</div>
          </section>
        ) : null}
      </div>
      <div className="mt-6 mb-3 flex items-center gap-3">
        <h2 className="text-md">Queue</h2>
        {app.canAct ? <button type="button" className="btn sm" disabled={app.busy} onClick={() => void app.act({ action: paused ? "queue-resume" : "queue-pause" }, paused ? "Queue resumed" : "Queue paused")}>{paused ? "Resume queue" : "Pause queue"}</button> : null}
      </div>
      {paused ? <p className="muted" role="status">The queue is paused. Nothing new starts; running work carries on.</p> : null}
      {queued.length === 0 ? <p className="muted">Nothing is queued.</p> : (
        <ul className="flex flex-col gap-4">
          {queued.map((s, i) => (
            <li key={s.id} className="flex flex-wrap justify-between gap-2 border-b-[0.0625rem] border-line py-2 text-(length:--text)">
              <span className="flex min-w-0 flex-wrap items-center gap-2"><span className="muted">{i + 1}.</span> <StateGlyph state={s.state} /> <button type="button" className="btn quiet sm mono name" onClick={() => app.select(s.id)}>{stepLabel(s)}</button> <ProviderMark family={s.provider} /></span>
              <span className="flex min-w-0 flex-wrap items-center gap-3">
                <span className="muted">{waitText(s, app.steps)}</span>
                {app.canAct ? (
                  <select className="field" style={{ width: "auto" }} aria-label={`Priority of ${stepLabel(s)}`} value={s.priority ?? "normal"} disabled={app.busy} onChange={(e) => void app.act({ action: "priority", ticket: s.id, value: e.target.value }, `Priority of ${stepLabel(s)}: ${e.target.value}`)}>
                    <option value="high">High</option>
                    <option value="normal">Normal</option>
                    <option value="low">Low</option>
                  </select>
                ) : null}
              </span>
            </li>
          ))}
        </ul>
      )}
      <h2 className="mt-6 mb-3 text-md">Cost per ticket</h2>
      {used.length === 0 ? <p className="muted">No token counts yet. They are read for Claude workers only.</p> : (
        <ul className="flex flex-col">
          {used.map((s) => (
            <li key={s.id} className="flex items-center justify-between gap-2 border-b-[0.0625rem] border-line py-2 text-(length:--text)">
              <button type="button" className="btn quiet sm mono name" onClick={() => app.select(s.id)}>{stepLabel(s)}</button>
              <span className="mono">{costText(s)}</span>
            </li>
          ))}
        </ul>
      )}
    </Gate>
  );
}
