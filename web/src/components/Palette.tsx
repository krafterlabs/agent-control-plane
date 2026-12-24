import { familiesOf } from "@/lib/domain/providers";
import { Command } from "cmdk";
import { useRef } from "react";
import { useApp } from "@/app/AppContext";
import { StateGlyph } from "@/components/glyphs";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { STATE_WORD, stepLabel } from "@/lib/domain/steps";
import type { Route } from "@/lib/prefs";
import { useTheme } from "@/lib/theme/ThemeProvider";

const GO: { route: Route; label: string; keys: string }[] = [
  { route: "inbox", label: "Go to Inbox", keys: "g i" },
  { route: "pipeline", label: "Go to Pipeline", keys: "g p" },
  { route: "ledger", label: "Go to Ledger", keys: "g l" },
  { route: "usage", label: "Go to Usage", keys: "g u" },
  { route: "settings", label: "Go to Settings", keys: "g s" },
];

export function Palette() {
  const app = useApp();
  const { mode, setMode } = useTheme();
  const input = useRef<HTMLInputElement>(null);
  const run = (fn: () => void) => () => {
    app.setPaletteOpen(false);
    fn();
  };
  const recent = [...app.steps].sort((a, b) => (b.startedAt ?? 0) - (a.startedAt ?? 0));
  const families = familiesOf(app.steps.map((s) => s.provider));
  const stepActions = app.steps.flatMap((s) => app.actionsFor(s).map((a) => ({ s, a })));
  return (
    <Dialog open={app.paletteOpen} onOpenChange={app.setPaletteOpen}>
      <DialogContent className="palette" aria-describedby="pal-desc" onOpenAutoFocus={(e) => { e.preventDefault(); input.current?.focus(); }}>
        <DialogTitle className="sr-only">Command palette</DialogTitle>
        <DialogDescription id="pal-desc" className="sr-only">Type a step id, a view or an action. Enter runs the highlighted item.</DialogDescription>
        <Command label="Command palette" loop>
          <Command.Input ref={input} className="pal-input" placeholder="Type a step id, a view or an action" />
          <Command.List className="pal-list">
            <Command.Empty className="p-3 text-xs text-muted">No match. Try a step id, or “inbox”.</Command.Empty>
            <Command.Group heading="Recent steps">
              {recent.map((s) => (
                <Command.Item key={`s-${s.id}`} value={`step ${stepLabel(s)} ${s.id} ${STATE_WORD[s.state]}`} className="pal-item" onSelect={run(() => { app.go("inbox"); app.select(s.id); })}>
                  <StateGlyph state={s.state} pulse={false} /><span className="t mono">{stepLabel(s)}</span><span className="d">{STATE_WORD[s.state]}</span><span className="kbd">Enter</span>
                </Command.Item>
              ))}
            </Command.Group>
            <Command.Group heading="Actions">
              {stepActions.map(({ s, a }) => (
                <Command.Item key={`a-${s.id}-${a.kind}`} value={`${a.label} ${stepLabel(s)} ${s.id} ${a.kind}`} className="pal-item" onSelect={run(() => app.ask(s, a))}>
                  <span className="t">{a.label} <span className="mono">{stepLabel(s)}</span></span><span className="d">shows the acp command</span>
                </Command.Item>
              ))}
              <Command.Item value="toggle theme dark light" className="pal-item" onSelect={run(() => setMode(mode === "dark" ? "light" : "dark"))}><span className="t">Toggle theme</span><span className="kbd">t</span></Command.Item>
              <Command.Item value="toggle sidebar" className="pal-item" onSelect={run(app.toggleSidebar)}><span className="t">Toggle sidebar</span><span className="kbd">[</span></Command.Item>
              <Command.Item value="keyboard shortcuts help" className="pal-item" onSelect={run(() => app.setShortcutsOpen(true))}><span className="t">Keyboard shortcuts</span><span className="kbd">?</span></Command.Item>
              <Command.Item value="clear filters reset" className="pal-item" onSelect={run(app.clearView)}><span className="t">Clear filters</span></Command.Item>
            </Command.Group>
            <Command.Group heading="Go to">
              {GO.map((g) => (
                <Command.Item key={g.route} value={g.label} className="pal-item" onSelect={run(() => app.go(g.route))}><span className="t">{g.label}</span><span className="kbd">{g.keys}</span></Command.Item>
              ))}
            </Command.Group>
            {families.length > 0 ? (
              <Command.Group heading="Filter">
                {families.map((f) => (
                  <Command.Item key={f} value={`filter provider ${f}`} className="pal-item" onSelect={run(() => app.setView({ provider: f }))}><span className="t">Only {f}</span></Command.Item>
                ))}
              </Command.Group>
            ) : null}
          </Command.List>
          <div className="p-3 text-xs text-muted">↑ ↓ move · Enter runs · Esc closes · ? lists shortcuts</div>
        </Command>
      </DialogContent>
    </Dialog>
  );
}
