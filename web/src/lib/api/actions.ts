import { API_TIMEOUT_MS, QUOTA_TIMEOUT_MS } from "./constants";
import { apiGet } from "./client";
import { asString, isRecord } from "./guards";

const CODE_KEY = "acp.actionCode";

export type ActionRequest = {
  action: "accept" | "fail" | "stop" | "rework" | "send" | "launch" | "review" | "setting" | "unset" | "role-add" | "role-remove" | "schedule-remove" | "pause" | "resume" | "queue-pause" | "queue-resume" | "priority";
  every?: string;
  goal?: string;
  access?: string;
  description?: string;
  key?: string;
  value?: string;
  ticket?: string;
  text?: string;
  role?: string;
  name?: string;
  cwd?: string;
  paths?: string;
  read_only?: boolean;
  worktree?: boolean;
};

export function takeActionCode(): boolean {
  const match = /^#code=([0-9a-f]+)$/.exec(window.location.hash);
  if (!match?.[1]) return false;
  window.sessionStorage.setItem(CODE_KEY, match[1]);
  history.replaceState(null, "", window.location.pathname + window.location.search);
  return true;
}

export const actionCode = (): string => window.sessionStorage.getItem(CODE_KEY) ?? "";

export async function actionsEnabled(): Promise<boolean> {
  try {
    const body = await apiGet("/api/actions");
    return isRecord(body) && body.enabled === true;
  } catch {
    return false;
  }
}

export async function runAction(request: ActionRequest): Promise<{ queued: boolean }> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), QUOTA_TIMEOUT_MS);
  try {
    const response = await fetch("/api/do", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Acp-Code": actionCode() },
      body: JSON.stringify(request),
      signal: controller.signal,
    });
    const body: unknown = await response.json().catch(() => null);
    if (!response.ok) {
      const reason = isRecord(body) && typeof body.error === "string" ? body.error : `HTTP ${response.status}`;
      throw new Error(reason);
    }
    return { queued: isRecord(body) && body.queued === true };
  } finally {
    clearTimeout(timeout);
  }
}

export async function ticketDetail(ticket: string): Promise<{ brief: string; report: string }> {
  const response = await fetch("/api/detail", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Acp-Code": actionCode() },
    body: JSON.stringify({ ticket }),
    signal: AbortSignal.timeout(API_TIMEOUT_MS),
  });
  const body: unknown = await response.json().catch(() => null);
  if (!response.ok || !isRecord(body)) {
    throw new Error(isRecord(body) && typeof body.error === "string" ? body.error : `HTTP ${response.status}`);
  }
  return { brief: asString(body.brief) ?? "", report: asString(body.report) ?? "" };
}
