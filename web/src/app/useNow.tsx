import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import { NOW_TICK_MS } from "./constants";

const NowCtx = createContext(Date.now());

export function useNow(): number {
  return useContext(NowCtx);
}

export function NowProvider({ children }: { children: ReactNode }) {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now()), NOW_TICK_MS);
    return () => window.clearInterval(id);
  }, []);
  return <NowCtx.Provider value={now}>{children}</NowCtx.Provider>;
}
