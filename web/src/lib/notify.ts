import { stepLabel, type Step } from "@/lib/domain/steps";

export function attentionIds(steps: Step[]): string[] {
  return steps.filter((s) => s.state === "needs" || s.state === "blocked").map((s) => `${s.id}:${s.state}`);
}

export function newAttention(previous: string[] | null, steps: Step[]): Step[] {
  if (previous === null) return [];
  const seen = new Set(previous);
  return steps.filter((s) => (s.state === "needs" || s.state === "blocked") && !seen.has(`${s.id}:${s.state}`));
}

export function notificationText(step: Step): { title: string; body: string } {
  return {
    title: step.state === "needs" ? `ACP: ${stepLabel(step)} needs you` : `ACP: ${stepLabel(step)} is blocked`,
    body: step.reason || (step.state === "needs" ? "It reported and waits for review." : "It cannot continue."),
  };
}
