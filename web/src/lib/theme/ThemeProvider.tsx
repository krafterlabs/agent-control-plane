import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { applyThemeAttributes, readStoredTheme, resolvedColorScheme } from "./applyTheme";
import {
  DEFAULT_DENSITY,
  DEFAULT_THEME_MODE,
  DENSITY_STORAGE_KEY,
  type Density,
  THEME_STORAGE_KEY,
  type ThemeMode,
} from "./constants";

export type ThemeContextValue = {
  mode: ThemeMode;
  density: Density;
  setMode: (mode: ThemeMode) => void;
  setDensity: (density: Density) => void;
};

const ThemeContext = createContext<ThemeContextValue | null>(null);

export function ThemeProvider({ children }: { children: ReactNode }) {
  const initial = readStoredTheme();
  const [mode, setModeState] = useState<ThemeMode>(
    initial.mode as ThemeMode,
  );
  const [density, setDensityState] = useState<Density>(
    initial.density as Density,
  );

  const setMode = useCallback((next: ThemeMode) => {
    setModeState(next);
    try {
      window.localStorage.setItem(THEME_STORAGE_KEY, next);
    } catch {
      return;
    }
  }, []);

  const setDensity = useCallback((next: Density) => {
    setDensityState(next);
    try {
      window.localStorage.setItem(DENSITY_STORAGE_KEY, next);
    } catch {
      return;
    }
  }, []);

  useEffect(() => {
    applyThemeAttributes(mode, density);
  }, [mode, density]);

  useEffect(() => {
    if (mode !== "auto") return;
    const mql = window.matchMedia("(prefers-color-scheme: dark)");
    const sync = () => {
      const scheme = resolvedColorScheme("auto");
      document.documentElement.setAttribute("data-color-scheme", scheme);
      document.documentElement.style.colorScheme = scheme;
    };
    sync();
    mql.addEventListener("change", sync);
    return () => mql.removeEventListener("change", sync);
  }, [mode]);

  const value = useMemo(
    () => ({ mode, density, setMode, setDensity }),
    [mode, density, setMode, setDensity],
  );

  return (
    <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
  );
}

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    return {
      mode: DEFAULT_THEME_MODE,
      density: DEFAULT_DENSITY,
      setMode: () => undefined,
      setDensity: () => undefined,
    };
  }
  return ctx;
}