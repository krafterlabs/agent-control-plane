import {
  DEFAULT_DENSITY,
  DEFAULT_THEME_MODE,
  DENSITY_STORAGE_KEY,
  isDensity,
  isThemeMode,
  THEME_STORAGE_KEY,
} from "./constants";

export function resolvedColorScheme(mode: string): "light" | "dark" {
  if (mode === "dark") return "dark";
  if (mode === "light") return "light";
  if (
    typeof window !== "undefined" &&
    window.matchMedia("(prefers-color-scheme: dark)").matches
  ) {
    return "dark";
  }
  return "light";
}

export function applyThemeAttributes(
  mode: string,
  density: string,
  root: HTMLElement = document.documentElement,
) {
  root.setAttribute("data-mode", mode);
  root.setAttribute("data-density", density);
  root.setAttribute("data-color-scheme", resolvedColorScheme(mode));
  root.style.colorScheme = resolvedColorScheme(mode);
}

export function readStoredTheme(): { mode: string; density: string } {
  let mode = DEFAULT_THEME_MODE;
  let density = DEFAULT_DENSITY;
  try {
    const storedMode = window.localStorage.getItem(THEME_STORAGE_KEY);
    const storedDensity = window.localStorage.getItem(DENSITY_STORAGE_KEY);
    if (isThemeMode(storedMode)) mode = storedMode;
    if (isDensity(storedDensity)) density = storedDensity;
  } catch {
    mode = DEFAULT_THEME_MODE;
    density = DEFAULT_DENSITY;
  }
  return { mode, density };
}

export function applyStoredThemeBeforePaint() {
  const { mode, density } = readStoredTheme();
  applyThemeAttributes(mode, density);
}