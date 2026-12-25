import { isRecord } from "@/lib/api/guards";
import { type Density, isDensity, isThemeMode, type ThemeMode } from "@/lib/theme/constants";

export type Appearance = { theme?: ThemeMode; density?: Density; notify?: boolean };

export function readAppearance(config: unknown): Appearance {
  const saved = isRecord(config) && isRecord(config.dashboard) ? config.dashboard : {};
  const out: Appearance = {};
  if (typeof saved.theme === "string" && isThemeMode(saved.theme)) out.theme = saved.theme;
  if (typeof saved.density === "string" && isDensity(saved.density)) out.density = saved.density;
  if (typeof saved.notify === "boolean") out.notify = saved.notify;
  return out;
}
