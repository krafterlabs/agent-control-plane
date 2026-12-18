import { useCallback, useEffect, useState } from "react";

export type AppRoute = "overview" | "pipeline";

export function parseRoute(hash: string): AppRoute {
  const normalized = hash.replace(/^#/, "");
  if (normalized === "/pipeline" || normalized === "pipeline") {
    return "pipeline";
  }
  return "overview";
}

export function useRoute(): {
  route: AppRoute;
  navigate: (route: AppRoute) => void;
} {
  const [route, setRoute] = useState<AppRoute>(() =>
    parseRoute(window.location.hash),
  );

  useEffect(() => {
    const onHash = () => setRoute(parseRoute(window.location.hash));
    window.addEventListener("hashchange", onHash);
    return () => window.removeEventListener("hashchange", onHash);
  }, []);

  const navigate = useCallback((next: AppRoute) => {
    const hash = next === "pipeline" ? "#/pipeline" : "#/overview";
    if (window.location.hash !== hash) {
      window.location.hash = hash;
    } else {
      setRoute(next);
    }
  }, []);

  return { route, navigate };
}