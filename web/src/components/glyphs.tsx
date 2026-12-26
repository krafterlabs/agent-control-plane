import type { ReactNode } from "react";
import { providerGlyph } from "@/lib/domain/providers";
import { STATE_WORD, type StepState } from "@/lib/domain/steps";

const RING = <circle cx="8" cy="8" r="6" fill="none" stroke="currentColor" strokeWidth="1.5" />;

const SHAPES: Record<StepState, ReactNode> = {
  running: (<>{RING}<circle className="core" cx="8" cy="8" r="2.5" fill="currentColor" /></>),
  needs: (<>{RING}<text x="8" y="11.2" textAnchor="middle" fontSize="8.5" fontWeight="700" fill="currentColor">?</text></>),
  blocked: (<><circle cx="8" cy="8" r="6.75" fill="currentColor" /><path d="M5.6 5.6l4.8 4.8M10.4 5.6l-4.8 4.8" stroke="var(--color-bg-raised)" strokeWidth="1.6" strokeLinecap="round" /></>),
  done: (<><circle cx="8" cy="8" r="6.75" fill="currentColor" /><path d="M5.2 8.2l2 2 3.6-4" fill="none" stroke="var(--color-bg-raised)" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" /></>),
  queued: <circle cx="8" cy="8" r="6" fill="none" stroke="currentColor" strokeWidth="1.5" strokeDasharray="2.4 2.4" />,
  paused: (<>{RING}<path d="M6.3 5.6v4.8M9.7 5.6v4.8" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" /></>),
};

export function StateGlyph({ state, pulse = true }: { state: StepState; pulse?: boolean }) {
  return (
    <span className={`sg${pulse && state === "running" ? " pulse" : ""}`} data-s={state} aria-hidden="true">
      <svg viewBox="0 0 16 16" focusable="false">{SHAPES[state]}</svg>
    </span>
  );
}

export function StateChip({ state }: { state: StepState }) {
  return (
    <span className="chip" data-s={state}>
      <StateGlyph state={state} />
      {STATE_WORD[state]}
    </span>
  );
}

export function ProviderMark({ family }: { family: string }) {
  return (
    <span className="prov">
      {family ? (
        <>
          <span className="pglyph" aria-hidden="true">
            {providerGlyph(family)}
          </span>{" "}
          {family}
        </>
      ) : null}
    </span>
  );
}
