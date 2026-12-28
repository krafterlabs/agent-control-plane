import { isAsking, type Step } from "./steps";

export type ActionKind = "accept" | "fail" | "rework" | "send" | "stop" | "review" | "pause" | "resume";

export type StepAction = {
  kind: ActionKind;
  label: string;
  command: string;
  confirm: boolean;
  primary: boolean;
};

function shellQuote(text: string): string {
  return `'${text.replace(/'/g, `'\\''`)}'`;
}

const SAFE_ID = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

export function commandFor(kind: ActionKind, rawId: string, text = ""): string {
  const id = SAFE_ID.test(rawId) ? rawId : shellQuote(rawId);
  switch (kind) {
    case "accept":
      return `acp close ${id}`;
    case "pause":
      return `acp pause ${id}`;
    case "resume":
      return `acp resume ${id}`;
    case "fail":
      return `acp close ${id} --failed --reason ${shellQuote(text || "closed from the dashboard")}`;
    case "stop":
      return `acp stop --reason ${shellQuote(text || "stopped from the dashboard")} ${id}`;
    case "review":
      return `acp launch code-reviewer --review ${id}`;
    case "rework":
      return `acp rework ${id}`;
    case "send":
      return `acp send ${id} ${shellQuote(text || "your message")}`;
  }
}

export function buttonText({ label }: Pick<StepAction, "label">, canAct: boolean): string {
  return canAct ? label : `${label}…`;
}

export function buttonTone({ kind, primary }: Pick<StepAction, "kind" | "primary">, canAct = true): "danger" | "primary" | "" {
  if (kind === "fail" || kind === "stop") return "danger";
  return primary && canAct ? "primary" : "";
}

export function actionsFor(step: Step, canAct = false): StepAction[] {
  const make = (kind: ActionKind, label: string, confirm: boolean, primary: boolean): StepAction => ({
    kind,
    label,
    command: commandFor(kind, step.id),
    confirm,
    primary,
  });
  if (step.acpState === "reported") return [make("accept", "Accept", true, true), ...(canAct ? [make("review", "Request review", false, false)] : []), make("fail", "Close as failed", true, false)];
  if (step.acpState === "failed" || step.acpState === "stale") return [make("rework", "Run again", false, true)];
  if (step.state === "blocked") return [make("fail", "Close as failed", true, true)];
  if (step.state === "running" || isAsking(step)) return [make("send", "Send message", false, true), ...(canAct ? [make("stop", "Stop", true, false)] : [])];
  if (step.state === "queued" && step.acpState === "queued" && canAct) return [make("pause", "Pause", true, false), make("stop", "Stop", true, false)];
  if (step.state === "paused" && canAct) return [make("resume", "Resume", false, true), make("stop", "Stop", true, false)];
  if (step.acpState === "closed") return [make("rework", "Run again", false, false)];
  return [];
}
