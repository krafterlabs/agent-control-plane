import { useRef, useState } from "react";
import { ThemeProvider, useTheme } from "@/lib/theme/ThemeProvider";
import { useRoute } from "@/lib/theme/useRoute";
import { CommandPalette } from "./CommandPalette";
import { Rail } from "./Rail";
import { SkipLink } from "./SkipLink";
import { TopBar, type StatusCounts } from "./TopBar";
import type { ConnectionState } from "./ConnectionIndicator";

type AppShellProps = {
  children: React.ReactNode;
  status?: StatusCounts;
  connection?: ConnectionState;
};

const DEFAULT_STATUS: StatusCounts = {
  running: 0,
  waiting: 0,
  queued: 0,
  blocked: 0,
};

function ShellInner({
  children,
  status,
  connection,
}: Required<Pick<AppShellProps, "status" | "connection">> & {
  children: React.ReactNode;
}) {
  const { route, navigate } = useRoute();
  const { mode, density, setMode, setDensity } = useTheme();
  const [paletteOpen, setPaletteOpen] = useState(false);
  const commandTriggerRef = useRef<HTMLButtonElement>(null);

  const title = route === "pipeline" ? "Pipeline" : "Overview";

  return (
    <div className="shell-root min-h-screen font-sans text-[length:var(--text-sm)] tabular-nums antialiased">
      <SkipLink />
      <div className="shell-grid grid min-h-screen min-[900px]:grid-cols-[232px_minmax(0,1fr)] max-[899px]:grid-cols-1">
        <Rail
          route={route}
          onNavigate={navigate}
          mode={mode}
          density={density}
          onModeChange={setMode}
          onDensityChange={setDensity}
          connection={connection}
        />
        <div className="flex min-w-0 flex-col">
          <TopBar
            title={title}
            status={status}
            onCommandOpen={() => setPaletteOpen(true)}
            commandTriggerRef={commandTriggerRef}
          />
          <main
            id="main-content"
            className="page-main w-full max-w-[1520px] flex-1 px-6 py-6 pb-8"
          >
            {children}
          </main>
        </div>
      </div>
      <CommandPalette
        open={paletteOpen}
        onOpenChange={setPaletteOpen}
        commandTriggerRef={commandTriggerRef}
        onNavigate={navigate}
        onModeChange={setMode}
        onDensityChange={setDensity}
      />
    </div>
  );
}

export function AppShell({
  children,
  status = DEFAULT_STATUS,
  connection = "live",
}: AppShellProps) {
  return (
    <ThemeProvider>
      <ShellInner status={status} connection={connection}>
        {children}
      </ShellInner>
    </ThemeProvider>
  );
}