import { providerGlyph } from "@/lib/domain/providers";
import { STATE_GLYPH, STATE_WORD, type StepState } from "@/lib/domain/steps";

export function StateGlyph({ state, pulse = true }: { state: StepState; pulse?: boolean }) {
  return (
    <span className={`sg${pulse && state === "running" ? " pulse" : ""}`} data-s={state} aria-hidden="true">
      {STATE_GLYPH[state]}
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

export function ProviderMark({ family, known }: { family: string; known?: string[] }) {
  return (
    <span className="prov">
      <span className="pglyph" aria-hidden="true">
        {providerGlyph(family, known)}
      </span>{" "}
      {family}
    </span>
  );
}
