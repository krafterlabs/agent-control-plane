import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { useApp } from "@/app/AppContext";
import { BREAKPOINT_RAIL } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { useNow } from "@/app/useNow";
import { StateGlyph } from "@/components/glyphs";
import { Gate } from "@/components/views/Gate";
import { familiesOf, providerGlyph } from "@/lib/domain/providers";
import { elapsedMs, STATE_WORD, STEP_STATES, stepLabel, type Step } from "@/lib/domain/steps";
import { matches } from "@/lib/domain/view";
import { duration, stamp } from "@/lib/format";
import { layoutRunMap, PAD } from "@/lib/runmap/layout";
import { rulerTicks } from "@/lib/runmap/ticks";
import { neighbour, type Dir } from "@/lib/runmap/navigate";
import { centerOn, fitViewport, isIconOnly, panBy, toContent, visibleRect, zoomAt, type Viewport } from "@/lib/runmap/viewport";

const MIN_TARGET_W = 600;

function trace(steps: Step[], id: string): Set<string> {
  const byId = new Map(steps.map((s) => [s.id, s]));
  const out = new Set<string>([id]);
  const walk = (start: string, next: (s: Step) => string[]) => {
    const stack = [start];
    while (stack.length > 0) {
      const cur = byId.get(stack.pop()!);
      if (!cur) continue;
      for (const n of next(cur)) if (!out.has(n)) { out.add(n); stack.push(n); }
    }
  };
  walk(id, (s) => s.deps);
  walk(id, (s) => s.dependents);
  return out;
}

export function PipelineView() {
  const app = useApp();
  const now = useNow();
  const host = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ w: 0, h: 0 });
  const [vp, setVp] = useState<Viewport>({ scale: 1, tx: 0, ty: 0 });
  const [auto, setAuto] = useState(true);
  const [hover, setHover] = useState<string | null>(null);
  const [drag, setDrag] = useState<{ x: number; y: number } | null>(null);
  const layout = useMemo(() => layoutRunMap(app.steps, now, Math.max(MIN_TARGET_W, size.w - 2 * PAD)), [app.steps, now, size.w]);
  const fit = useCallback(() => fitViewport({ w: layout.width, h: layout.height }, size), [layout.width, layout.height, size]);

  useLayoutEffect(() => {
    const el = host.current;
    if (!el) return;
    const measure = () => setSize({ w: el.clientWidth, h: el.clientHeight });
    measure();
    const ro = new ResizeObserver(measure);
    ro.observe(el);
    return () => ro.disconnect();
  }, [app.health, app.steps.length === 0]);

  useEffect(() => {
    if (auto && size.w > 0) setVp(fit());
  }, [auto, fit, size.w]);

  const manual = (next: Viewport) => { setAuto(false); setVp(next); };
  const zoom = (factor: number, px = size.w / 2, py = size.h / 2) => manual(zoomAt(vp, factor, px, py));

  const vpRef = useRef(vp);
  vpRef.current = vp;
  useEffect(() => {
    const el = host.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const rect = el.getBoundingClientRect();
      const cur = vpRef.current;
      setAuto(false);
      if (e.ctrlKey || e.metaKey) setVp(zoomAt(cur, Math.exp(-e.deltaY * 0.01), e.clientX - rect.left, e.clientY - rect.top));
      else setVp(panBy(cur, -e.deltaX, -e.deltaY));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, [app.health, app.steps.length === 0]);
  const reveal = (id: string) => {
    const n = layout.nodes.find((x) => x.id === id);
    if (!n) return;
    const v = visibleRect(vp, size);
    if (n.x < v.x || n.y < v.y || n.x + n.w > v.x + v.w || n.y + n.h > v.y + v.h) manual(centerOn(vp, size, n.x + n.w / 2, n.y + n.h / 2));
  };
  const onKey = (e: React.KeyboardEvent) => {
    const k = e.key;
    const card = (e.target as HTMLElement).closest<HTMLElement>(".rcard");
    const dirs: Record<string, Dir> = { ArrowLeft: "left", ArrowRight: "right", ArrowUp: "up", ArrowDown: "down" };
    if (card && dirs[k]) {
      const next = neighbour(layout.nodes, layout.edges, card.dataset.node ?? "", dirs[k]!);
      if (next) {
        reveal(next);
        window.setTimeout(() => host.current?.querySelector<HTMLElement>(`[data-node="${CSS.escape(next)}"]`)?.focus(), 0);
      }
      e.preventDefault();
      return;
    }
    if (k === "+" || k === "=") zoom(1.2);
    else if (k === "-") zoom(1 / 1.2);
    else if (k === "0") { setAuto(true); setVp(fit()); }
    else if (k === "ArrowLeft") manual(panBy(vp, 60, 0));
    else if (k === "ArrowRight") manual(panBy(vp, -60, 0));
    else if (k === "ArrowUp") manual(panBy(vp, 0, 60));
    else if (k === "ArrowDown") manual(panBy(vp, 0, -60));
    else return;
    e.preventDefault();
  };

  const focus = hover ?? app.selectedId;
  const traced = useMemo(() => (focus ? trace(app.steps, focus) : null), [app.steps, focus]);
  const icon = isIconOnly(vp);
  const byId = new Map(app.steps.map((s) => [s.id, s]));
  const start = layout.hasData ? layout.t0 : now;
  const counts = app.counts;
  const view = visibleRect(vp, size);
  const narrow = useWidth() < BREAKPOINT_RAIL;
  const lastCard = Math.max(0, ...layout.nodes.map((n) => n.x + n.w));
  const mm = { w: 160, h: 72 };
  const k = layout.width > 0 && layout.height > 0 ? Math.min(mm.w / layout.width, mm.h / layout.height) : 1;
  const runElapsed = app.steps.some((s) => s.startedAt !== null) ? layout.runEndMs - start : null;
  const unknown = layout.nodes.filter((n) => !n.timeKnown).length;

  const zoomControls = (
    <div className="zoomctl" role="group" aria-label="Zoom">
      <button type="button" className="btn sm icon" aria-label="Zoom out" onClick={() => zoom(1 / 1.2)}>−</button>
      <button type="button" className="btn sm" aria-label="Zoom 1 to 1" onClick={() => manual({ ...centerOn({ ...vp, scale: 1 }, size, toContent(vp, size.w / 2, size.h / 2).x, toContent(vp, size.w / 2, size.h / 2).y) })}>1:1</button>
      <button type="button" className="btn sm icon" aria-label="Zoom in" onClick={() => zoom(1.2)}>+</button>
      <button type="button" className={`btn sm${auto ? " primary" : ""}`} aria-pressed={auto} onClick={() => { setAuto(true); setVp(fit()); }}>Fit</button>
    </div>
  );
  const legend = (
    <>
      <span className="flex flex-wrap items-center gap-3" aria-label="States">{STEP_STATES.map((s) => (<span key={s} className="chip" data-s={s}><StateGlyph state={s} pulse={false} />{STATE_WORD[s]}</span>))}</span>
      <span className="flex flex-wrap items-center gap-3" aria-label="Providers">{familiesOf(app.steps.map((s) => s.provider)).map((f) => (<span key={f}>{providerGlyph(f)} {f}</span>))}</span>
      <span className="flex flex-wrap items-center gap-3"><span>Card: state, name, provider mark, role, time taken. The bar along the foot is its duration.</span></span>
      <span className="flex flex-wrap items-center gap-3"><span>— waits on</span><span>╌ not started yet</span>{layout.breaks.length > 0 ? <span>┊ idle time left out</span> : null}{layout.finished ? null : <span>┆ now</span>}{unknown > 0 ? <span>Dashed card: ACP recorded no time for it, so it sits after what it waited on.</span> : null}</span>
    </>
  );

  return (
    <Gate needsSteps>
      <div className="flex min-h-0 flex-1 flex-col">
        <div className="flex flex-wrap items-center gap-x-6 gap-y-2 border-b-[0.0625rem] border-line px-4 py-3 text-(length:--text)">
          <span>Run <b className="font-semibold">{runElapsed !== null ? duration(runElapsed) : "not started"}</b></span>
          {runElapsed !== null ? <span>Started <b className="mono font-semibold">{stamp(start, now)}</b></span> : null}
          <span>Cost so far <b className="muted font-semibold">not reported</b></span>
          {STEP_STATES.filter((s) => counts[s] > 0).map((s) => (<span key={s} className="chip" data-s={s}><StateGlyph state={s} pulse={false} />{counts[s]} {STATE_WORD[s]}</span>))}
        </div>
        <div className="canvas" ref={host} tabIndex={0} role="application" aria-label="Run map. Arrow keys pan; on a ticket they move to the ticket it waits on or that waits on it, plus and minus zoom, 0 fits the run to the window. The Ledger lists the same tickets as a table." data-drag={drag !== null}
          onKeyDown={onKey}
          onPointerDown={(e) => { if ((e.target as HTMLElement).closest(".rcard,.zoomctl,.minimap")) return; (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId); setDrag({ x: e.clientX, y: e.clientY }); }}
          onPointerMove={(e) => { if (drag) { manual(panBy(vp, e.clientX - drag.x, e.clientY - drag.y)); setDrag({ x: e.clientX, y: e.clientY }); } }}
          onPointerUp={() => setDrag(null)} onPointerCancel={() => setDrag(null)}>
          <div className="world" style={{ transform: `translate(${vp.tx}px, ${vp.ty}px) scale(${vp.scale})`, width: layout.width, height: layout.height }}>
            <svg className="edges" width={layout.width} height={layout.height} aria-hidden="true">
              <defs><marker id="edge-arrow" viewBox="0 0 8 8" refX="7" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse" orient="auto"><path className="arrowhead" d="M0 0L8 4L0 8z" /></marker></defs>
              {layout.edges.map((e) => (
                <path key={`${e.from}\u0000${e.to}`} className="edge" d={e.path} data-dashed={e.dashed} markerEnd="url(#edge-arrow)" data-trace={traced ? (traced.has(e.from) && traced.has(e.to) ? "on" : "off") : undefined} />
              ))}
            </svg>
            {layout.breaks.map((x) => (<div key={x} className="idlebreak" style={{ left: x, height: layout.height }} title="Idle time left out" aria-hidden="true" />))}
            {layout.finished ? null : <div className="nowline" style={{ left: layout.nowX, top: 0, height: layout.height }} aria-hidden="true" />}
            {layout.nodes.map((n) => {
              const s = byId.get(n.id)!;
              const dim = !matches(s, app.view);
              return (
                <button key={n.id} type="button" className="rcard" data-node={n.id} data-s={s.state} data-icon={icon} data-unknown={!n.timeKnown} data-fade={traced ? !traced.has(n.id) : undefined} data-dim={dim} aria-pressed={app.selectedId === n.id}
                  style={{ left: n.x, top: n.y, width: n.w, height: n.h }} aria-label={`${stepLabel(s)}, ${STATE_WORD[s.state]}, ${s.provider} ${s.role}${n.timeKnown ? "" : ", time not recorded"}`}
                  onClick={() => app.select(n.id)} onPointerEnter={() => setHover(n.id)} onPointerLeave={() => setHover(null)} onFocus={() => setHover(n.id)} onBlur={() => setHover(null)}>
                  <span className="l1"><StateGlyph state={s.state} /><span className="mono">{stepLabel(s)}</span></span>
                  <span className="l2">{s.provider ? <span className="pglyph" aria-hidden="true">{providerGlyph(s.provider)}</span> : null}<span className="role">{s.role}</span><span>· {STATE_WORD[s.state]}</span>{elapsedMs(s, now) !== null ? <span>· {duration(elapsedMs(s, now))}</span> : null}{!n.timeKnown ? <span>· no time</span> : null}</span>
                  <span className="dur" style={{ width: n.durW }} />
                </button>
              );
            })}
          </div>
          <div className="ruler" aria-hidden="true">
            {layout.hasData ? rulerTicks(layout.segments, layout.pxPerMinute, vp.scale, size.w, vp.tx, layout.runEndMs - start, lastCard).map((t) => (<span key={t.x} className="tick" style={{ left: vp.tx + t.x * vp.scale }}>{t.label}</span>)) : null}
          </div>
          {layout.finished ? null : <span className="nowmark" style={{ left: vp.tx + layout.nowX * vp.scale }} aria-hidden="true">now</span>}
          <div className="minimap" aria-hidden="true" onPointerDown={(e) => { const r = e.currentTarget.getBoundingClientRect(); manual(centerOn(vp, size, (e.clientX - r.left) / k, (e.clientY - r.top) / k)); }}>
            {layout.nodes.map((n) => (<i key={n.id} data-s={byId.get(n.id)!.state} style={{ left: n.x * k, top: n.y * k, width: Math.max(2, n.w * k), height: Math.max(2, n.h * k) }} />))}
            <span className="vp" style={{ left: view.x * k, top: view.y * k, width: view.w * k, height: view.h * k }} />
          </div>
          {narrow ? null : zoomControls}
        </div>
        {narrow ? (
          <div className="flex items-start gap-3 border-t-[0.0625rem] border-line px-4 py-2">
            <details className="min-w-0 flex-1 text-xs text-muted">
              <summary className="legend-toggle">Legend</summary>
              <div className="flex max-h-[30vh] flex-wrap gap-x-6 gap-y-2 overflow-auto pt-2">{legend}</div>
            </details>
            {zoomControls}
          </div>
        ) : (
          <div className="flex flex-wrap gap-x-6 gap-y-2 border-t-[0.0625rem] border-line px-4 py-3 text-xs text-muted">{legend}</div>
        )}
      </div>
    </Gate>
  );
}

