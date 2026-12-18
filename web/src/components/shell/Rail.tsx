import type { ReactNode } from "react";
import {
  LayoutGrid,
  GitBranch,
  Users,
  List,
  Settings,
} from "lucide-react";
import { cn } from "@/lib/utils";
import type { Density, ThemeMode } from "@/lib/theme/constants";
import { BrandLogo } from "./BrandLogo";
import { ConnectionIndicator, type ConnectionState } from "./ConnectionIndicator";
import { SegmentedControl } from "./SegmentedControl";
import type { AppRoute } from "@/lib/theme/useRoute";

type NavDef = {
  route?: AppRoute;
  label: string;
  icon: ReactNode;
  soon?: string;
};

const NAV: NavDef[] = [
  { route: "overview", label: "Overview", icon: <LayoutGrid className="size-[18px]" /> },
  { route: "pipeline", label: "Pipeline", icon: <GitBranch className="size-[18px]" /> },
  { label: "Agents", icon: <Users className="size-[18px]" />, soon: "soon" },
  { label: "Events", icon: <List className="size-[18px]" />, soon: "soon" },
  { label: "Settings", icon: <Settings className="size-[18px]" />, soon: "soon" },
];

type RailProps = {
  route: AppRoute;
  onNavigate: (route: AppRoute) => void;
  mode: ThemeMode;
  density: Density;
  onModeChange: (mode: ThemeMode) => void;
  onDensityChange: (density: Density) => void;
  connection: ConnectionState;
};

export function Rail({
  route,
  onNavigate,
  mode,
  density,
  onModeChange,
  onDensityChange,
  connection,
}: RailProps) {
  return (
    <aside
      className={cn(
        "shell-rail flex flex-col gap-1 border-border",
        "max-[899px]:static max-[899px]:h-auto max-[899px]:w-full max-[899px]:flex-row max-[899px]:flex-wrap max-[899px]:items-center max-[899px]:border-r-0 max-[899px]:border-b max-[899px]:p-3",
        "min-[900px]:sticky min-[900px]:top-0 min-[900px]:h-screen min-[900px]:w-[232px] min-[900px]:shrink-0 min-[900px]:overflow-auto min-[900px]:border-r min-[900px]:p-6 min-[900px]:pl-4",
      )}
      aria-label="Main"
    >
      <div className="flex items-center gap-3 px-2 pb-6 font-bold text-[length:var(--text-md)] tracking-tight max-[899px]:pb-0">
        <BrandLogo className="text-primary" />
        ACP
      </div>
      <nav className="flex flex-col gap-1 max-[899px]:flex-row max-[899px]:flex-wrap">
        {NAV.map((item) => {
          if (item.route) {
            const active = route === item.route;
            return (
              <button
                key={item.label}
                type="button"
                className={cn(
                  "nv-item flex w-full items-center gap-3 rounded-[var(--radius-ctl)] border-0 bg-transparent px-3 py-2 text-left text-muted-foreground transition-colors hover:bg-accent hover:text-foreground max-[899px]:w-auto",
                  active &&
                    "bg-card font-semibold text-foreground shadow-[inset_0_0_0_1px_var(--border)]",
                )}
                aria-current={active ? "page" : undefined}
                onClick={() => onNavigate(item.route!)}
              >
                {item.icon}
                {item.label}
              </button>
            );
          }
          return (
            <button
              key={item.label}
              type="button"
              disabled
              className="nv-item flex w-full items-center gap-3 rounded-[var(--radius-ctl)] border-0 bg-transparent px-3 py-2 text-left text-muted-foreground opacity-50 max-[899px]:w-auto"
            >
              {item.icon}
              {item.label}
              <span className="soon ml-auto text-xs text-muted-foreground max-[899px]:hidden">
                {item.soon}
              </span>
            </button>
          );
        })}
      </nav>
      <div className="shell-rail-meta flex flex-1 flex-col max-[899px]:hidden">
        <ConnectionIndicator state={connection} />
        <SegmentedControl
          label="Theme"
          value={mode}
          options={[
            { value: "light", label: "Light" },
            { value: "auto", label: "Auto" },
            { value: "dark", label: "Dark" },
          ]}
          onChange={onModeChange}
        />
        <SegmentedControl
          label="Density"
          value={density}
          options={[
            { value: "comfortable", label: "Comfortable" },
            { value: "compact", label: "Compact" },
          ]}
          onChange={onDensityChange}
          className="mt-2"
        />
      </div>
    </aside>
  );
}