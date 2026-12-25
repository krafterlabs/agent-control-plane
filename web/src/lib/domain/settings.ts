import { isRecord } from "@/lib/api/guards";

export type SettingKind = "bool" | "number" | "list" | "text";
export type SettingRow = { key: string; label: string; kind: SettingKind; value: string; numeric: boolean; choices?: string[] };
export type SettingSection = { title: string; rows: SettingRow[] };

const HIDDEN = /^(version|dashboard::(theme|density|notify)$|pricing(::|$)|providers::[^:]+::(adapter|command))/;

const CHOICES: [RegExp, string[]][] = [
  [/^keep_awake$/, ["ask", "yes", "no"]],
  [/^default_role$/, ["ask", "orchestrator", "none"]],
  [/::access$/, ["read_only", "scoped_write"]],
];

const TITLES: Record<string, string> = { providers: "Providers", profiles: "Profiles", routes: "Routes" };

function rowOf(key: string, raw: unknown): SettingRow | null {
  const label = key.replace(/^(providers|profiles|routes)::/, "").split("::").join(" · ").replaceAll("_", " ");
  const base = { key, label, numeric: false, choices: CHOICES.find(([re]) => re.test(key))?.[1] };
  if (typeof raw === "boolean") return { ...base, kind: "bool", value: String(raw) };
  if (typeof raw === "number") return { ...base, kind: "number", value: String(raw) };
  if (typeof raw === "string") return { ...base, kind: "text", value: raw };
  if (Array.isArray(raw)) return { ...base, kind: "list", numeric: typeof raw[0] === "number", value: raw.join(", ") };
  if (raw === null && key === "review_required") return { ...base, kind: "list", value: "" };
  if (raw === null && /^providers::[^:]+::enabled$/.test(key)) return { ...base, kind: "bool", value: "true" };
  return null;
}

function walk(key: string, raw: unknown): SettingRow[] {
  if (HIDDEN.test(key)) return [];
  if (isRecord(raw) && !Array.isArray(raw)) return Object.keys(raw).sort().flatMap((k) => walk(`${key}::${k}`, raw[k]));
  const row = rowOf(key, raw);
  return row ? [row] : [];
}

export function settingSections(config: unknown): SettingSection[] {
  if (!isRecord(config)) return [];
  const sections: SettingSection[] = [{ title: "General", rows: [] }, ...Object.values(TITLES).map((title) => ({ title, rows: [] })), { title: "Advanced", rows: [] }];
  for (const top of Object.keys(config).sort()) {
    const rows = walk(top, config[top]);
    const general = !isRecord(config[top]) || top === "dashboard";
    const title = TITLES[top] ?? (general ? "General" : "Advanced");
    sections.find((s) => s.title === title)?.rows.push(...rows);
  }
  return sections.filter((s) => s.rows.length > 0);
}

export function encodeSetting(row: SettingRow, draft: string): string {
  if (row.kind === "bool" || row.kind === "number") return draft.trim();
  if (row.kind === "text") return JSON.stringify(draft);
  const items = draft.split(",").map((s) => s.trim()).filter(Boolean);
  return JSON.stringify(row.numeric ? items.map((s) => (/^-?\d+$/.test(s) ? Number(s) : s)) : items);
}

export function filterSections(sections: SettingSection[], query: string): SettingSection[] {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  if (words.length === 0) return sections;
  return sections
    .map((s) => ({ ...s, rows: s.rows.filter((r) => words.every((w) => `${s.title} ${r.label}`.toLowerCase().includes(w))) }))
    .filter((s) => s.rows.length > 0);
}
