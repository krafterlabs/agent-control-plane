import { useApp } from "@/app/AppContext";
import { BREAKPOINT_DOCK } from "@/app/constants";
import { useWidth } from "@/app/useWidth";
import { CommandDialog, ShortcutsDialog, Toasts } from "@/components/Dialogs";
import { FilterBar } from "@/components/FilterBar";
import { Header } from "@/components/Header";
import { Inspector } from "@/components/Inspector";
import { NewTicketDialog } from "@/components/NewTicket";
import { Palette } from "@/components/Palette";
import { Sidebar, useSidebarMode } from "@/components/Sidebar";
import { InboxView } from "@/components/views/Inbox";
import { LedgerView } from "@/components/views/Ledger";
import { PipelineView } from "@/components/views/Pipeline";
import { SettingsView } from "@/components/views/Settings";
import { UsageView } from "@/components/views/Usage";

export function AppShell() {
  const app = useApp();
  const mode = useSidebarMode(app.sidebarCollapsed);
  const width = useWidth();
  const docked = width >= BREAKPOINT_DOCK;
  const View = { inbox: InboxView, pipeline: PipelineView, ledger: LedgerView, usage: UsageView, settings: SettingsView }[app.route];
  const flush = app.route === "pipeline";
  return (
    <div className="app" data-sidebar={mode}>
      <a className="skip" href="#main" onClick={(e) => { e.preventDefault(); document.getElementById("main")?.focus(); }}>Skip to content</a>
      <Sidebar mode={mode} />
      <div className="content" data-narrow={mode === "drawer"} data-stale={app.health === "disconnected"}>
        <Header showMenu={mode === "drawer"} />
        {app.route === "usage" || app.route === "settings" ? null : <FilterBar full={app.route === "inbox"} />}
        <div className="body">
          <main id="main" className={`main${flush ? " flush" : ""}`} tabIndex={-1}>
            <div className="stale-dim" style={flush ? { display: "contents" } : undefined}><View /></div>
          </main>
          {app.selected ? <Inspector mode={docked ? "docked" : "sheet"} /> : null}
        </div>
      </div>
      <Palette />
      <ShortcutsDialog />
      <CommandDialog />
      <NewTicketDialog />
      <Toasts />
    </div>
  );
}
