import { useApp } from "@/app/AppContext";
import { BREAKPOINT_DOCK } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { CommandDialog, ShortcutsDialog, Toasts } from "@/components/Dialogs";
import { Header } from "@/components/Header";
import { Inspector } from "@/components/Inspector";
import { Palette } from "@/components/Palette";
import { Sidebar, useSidebarMode } from "@/components/Sidebar";
import { InboxView } from "@/components/views/Inbox";
import { LedgerView } from "@/components/views/Ledger";
import { PipelineView } from "@/components/views/Pipeline";
import { UsageView } from "@/components/views/Usage";

export function AppShell() {
  const app = useApp();
  const mode = useSidebarMode(app.sidebarCollapsed);
  const width = useWidth();
  const docked = width >= BREAKPOINT_DOCK;
  const View = { inbox: InboxView, pipeline: PipelineView, ledger: LedgerView, usage: UsageView }[app.route];
  return (
    <div className="app" data-sidebar={mode}>
      <a className="skip" href="#main" onClick={(e) => { e.preventDefault(); document.getElementById("main")?.focus(); }}>Skip to content</a>
      <Sidebar mode={mode} />
      <div className="frame" data-narrow={mode === "drawer"}>
        <Header showMenu={mode === "drawer"} />
        <div className="body">
          <main id="main" className={`card${app.route === "pipeline" ? " flush" : ""}`} data-stale={app.health === "disconnected"} tabIndex={-1}>
            <div className="stale-dim" style={app.route === "pipeline" ? { display: "contents" } : undefined}><View /></div>
          </main>
          {app.selected ? <Inspector mode={docked ? "docked" : "sheet"} /> : null}
        </div>
      </div>
      <Palette />
      <ShortcutsDialog />
      <CommandDialog />
      <Toasts />
    </div>
  );
}
