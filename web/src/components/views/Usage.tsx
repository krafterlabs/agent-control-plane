import { useApp } from "@/app/AppContext";
import { RefreshQuotaButton } from "@/components/ui/RefreshQuotaButton";
import { Gate } from "@/components/views/Gate";
import { Meter, QuotaTile } from "@/components/views/Strip";
import { ProviderMark, StateGlyph } from "@/components/glyphs";
import { providerGlyph } from "@/lib/domain/providers";
import { quotaByProvider } from "@/lib/domain/quota";
import { pendingDeps, providerFamily } from "@/lib/domain/steps";
import { ago } from "@/lib/format";

export function UsageView() {
  const app = useApp();
  const quota = quotaByProvider(app.snapshot.state?.quota ?? []);
  const families = quota.map((q) => providerFamily(q.provider));
  const queued = app.steps.filter((s) => s.state === "queued");
  return (
    <Gate>
      <div className="ugrid">
        <QuotaTile wide={false} />
        <section className="tile" aria-labelledby="t-5h">
          <h2 id="t-5h">Five-hour window</h2>
          {quota.some((q) => q.fiveHour !== null) ? (
            <div className="meters">
              {quota.map((q) => q.fiveHour === null ? null : <Meter key={q.provider} label={q.provider} glyph={providerGlyph(providerFamily(q.provider), families)} percent={q.fiveHour} ceiling={null} pool="five-hour" />)}
            </div>
          ) : <p className="muted" style={{ margin: 0 }}>No five-hour usage recorded.</p>}
          {quota.length > 0 ? <div className="foot-note flex items-center justify-between gap-2"><span>Recorded {ago(Math.max(...quota.map((q) => Date.parse(q.recordedAt))), app.now)}</span><RefreshQuotaButton /></div> : null}
        </section>
      </div>
      <h2 className="sect">Queue</h2>
      {queued.length === 0 ? <p className="muted">Nothing is waiting.</p> : (
        <ul className="plist" style={{ listStyle: "none", padding: 0, margin: 0 }}>
          {queued.map((s, i) => {
            const waits = pendingDeps(s, app.steps);
            return (
              <li key={s.id} className="pcost">
                <span><span className="muted">{i + 1}.</span> <StateGlyph state="queued" /> <button type="button" className="btn quiet sm mono" onClick={() => app.select(s.id)}>{s.id}</button> <ProviderMark family={s.provider} /></span>
                <span className="muted">{waits.length > 0 ? `Waits for ${waits.join(", ")}` : s.reason || "Ready to launch"}</span>
              </li>
            );
          })}
        </ul>
      )}
      <p className="muted" style={{ marginTop: "var(--space-6)" }}>Cost is not shown: ACP does not report it to the dashboard yet.</p>
    </Gate>
  );
}
