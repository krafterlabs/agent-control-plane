import { asNumber, isRecord } from "@/lib/api/guards";
import type { QuotaRow } from "@/lib/api/types";

export type QuotaLevel = "under" | "near" | "past";

const NEAR_MARGIN_POINTS = 10;
const DEFAULT_WARN_PERCENT = 70;

export function quotaLevel(percent: number, ceiling: number | null): QuotaLevel {
  if (ceiling === null) return percent >= DEFAULT_WARN_PERCENT ? "near" : "under";
  if (percent >= ceiling) return "past";
  return percent >= ceiling - NEAR_MARGIN_POINTS ? "near" : "under";
}

export const LEVEL_WORD: Record<QuotaLevel, string> = {
  under: "Within limit",
  near: "Near limit",
  past: "Past ceiling",
};

export type ProviderQuota = { provider: string; weekly: number | null; sonnetWeekly: number | null; fiveHour: number | null; recordedAt: string; ceiling: number | null };

export function configCeilings(config: unknown): [string, number][] {
  if (!isRecord(config) || !isRecord(config.providers)) return [];
  return Object.entries(config.providers).flatMap(([name, p]): [string, number][] => {
    const ceiling = isRecord(p) ? asNumber(p.quota_ceiling_pct) : null;
    return ceiling ? [[name, ceiling]] : [];
  });
}

export function quotaByProvider(rows: QuotaRow[]): ProviderQuota[] {
  const map = new Map<string, ProviderQuota>();
  for (const r of rows) {
    const cur = map.get(r.provider) ?? { provider: r.provider, weekly: null, sonnetWeekly: null, fiveHour: null, recordedAt: r.recorded_at, ceiling: null };
    if (r.pool === "seven_day") cur.weekly = r.percent;
    if (r.pool === "seven_day_sonnet") cur.sonnetWeekly = r.percent;
    if (r.pool === "five_hour") cur.fiveHour = r.percent;
    if (r.ceiling_pct !== undefined) cur.ceiling = r.ceiling_pct;
    if (r.recorded_at > cur.recordedAt) cur.recordedAt = r.recorded_at;
    map.set(r.provider, cur);
  }
  return [...map.values()].sort((a, b) => a.provider.localeCompare(b.provider));
}
