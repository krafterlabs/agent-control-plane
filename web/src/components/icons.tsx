import type { ReactNode } from "react";

export type IconName = "inbox" | "pipeline" | "ledger" | "usage" | "side" | "menu" | "theme" | "density" | "chev" | "close" | "up" | "down" | "bell" | "warn" | "settings";

const PATHS: Record<IconName, ReactNode> = {
  inbox: (<><path d="M2 9l2-5h8l2 5v3a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V9z" /><path d="M2 9h3.5l1 1.5h3L10.5 9H14" /></>),
  pipeline: (<><circle cx="3.5" cy="4" r="1.5" /><circle cx="3.5" cy="12" r="1.5" /><circle cx="12.5" cy="8" r="1.5" /><path d="M5 4h2a2 2 0 0 1 2 2v.5M5 12h2a2 2 0 0 0 2-2v-.5M9 8h2" /></>),
  ledger: <path d="M3 4h10M3 8h10M3 12h6" />,
  usage: (<><path d="M2.5 11.5a5.5 5.5 0 1 1 11 0" /><path d="M8 11.5L10.5 8" /></>),
  side: (<><rect x="2" y="3" width="12" height="10" rx="2" /><path d="M6 3v10" /></>),
  menu: <path d="M3 4.5h10M3 8h10M3 11.5h10" />,
  theme: (<><circle cx="8" cy="8" r="3" /><path d="M8 1.5v1.5M8 13v1.5M1.5 8H3M13 8h1.5M3.4 3.4l1 1M11.6 11.6l1 1M3.4 12.6l1-1M11.6 4.4l1-1" /></>),
  density: <path d="M3 4h10M3 8h10M3 12h10" />,
  chev: <path d="M4 6l4 4 4-4" />,
  close: <path d="M4 4l8 8M12 4l-8 8" />,
  up: <path d="M4 10l4-4 4 4" />,
  down: <path d="M4 6l4 4 4-4" />,
  bell: (<><path d="M4 11V7a4 4 0 0 1 8 0v4l1 1.5H3z" /><path d="M6.5 14h3" /></>),
  settings: (<><path d="M2 5h6M12 5h2M2 11h2M8 11h6" /><circle cx="10" cy="5" r="2" /><circle cx="6" cy="11" r="2" /></>),
  warn: (<><path d="M8 2l6.5 11.5h-13z" /><path d="M8 6.5v3M8 11.2v.1" /></>),
};

export function Icon({ name, className }: { name: IconName; className?: string }) {
  return (
    <svg className={`i${className ? ` ${className}` : ""}`} viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      {PATHS[name]}
    </svg>
  );
}
