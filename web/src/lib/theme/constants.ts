export const THEME_STORAGE_KEY = "acp.theme";
export const DENSITY_STORAGE_KEY = "acp.density";

export type ThemeMode = "light" | "dark" | "auto";
export type Density = "comfortable" | "compact";

export const THEME_MODES: ThemeMode[] = ["light", "dark", "auto"];
export const DENSITIES: Density[] = ["comfortable", "compact"];

export const DEFAULT_THEME_MODE: ThemeMode = "auto";
export const DEFAULT_DENSITY: Density = "comfortable";

export function isThemeMode(value: string | null): value is ThemeMode {
  return value !== null && (THEME_MODES as string[]).includes(value);
}

export function isDensity(value: string | null): value is Density {
  return value !== null && (DENSITIES as string[]).includes(value);
}