import { activityWords, isAsking, needsAttention, stepLabel, type Step } from "@/lib/domain/steps";

export function attentionIds(steps: Step[]): string[] {
  return steps.filter(needsAttention).map((s) => `${s.id}:${s.state}`);
}

export function newAttention(previous: string[] | null, steps: Step[]): Step[] {
  if (previous === null) return [];
  const seen = new Set(previous);
  return steps.filter((s) => needsAttention(s) && !seen.has(`${s.id}:${s.state}`));
}

export function notificationText(step: Step): { title: string; body: string } {
  const title = step.state === "needs" ? `ACP: ${stepLabel(step)} needs you` : `ACP: ${stepLabel(step)} is blocked`;
  if (isAsking(step)) return { title, body: `It ${activityWords("waiting_input", step.activity?.tool, step.activity?.heuristic).replace("asking", "is asking")}.` };
  return { title, body: step.reason || (step.state === "needs" ? "It reported and waits for review." : "It cannot continue.") };
}
