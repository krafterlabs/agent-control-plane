import { familiesOf } from "@/lib/domain/providers";
import { Command } from "cmdk";
import { useRef } from "react";
import { useApp } from "@/app/AppContext";
import { StateGlyph } from "@/components/glyphs";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { buttonText } from "@/lib/domain/actions";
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

const LIST = "max-h-[50vh] overflow-auto mt-[var(--space-2)] [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:text-muted [&_[cmdk-group-heading]]:px-[var(--space-3)] [&_[cmdk-group-heading]]:pt-[var(--space-2)] [&_[cmdk-group-heading]]:pb-[var(--space-1)] [&_[cmdk-group-heading]]:font-semibold";
const ITEM = "group/item flex items-center gap-[var(--space-3)] min-h-[2.25rem] px-[var(--space-3)] rounded-[var(--radius-md)] cursor-pointer text-(length:--text) data-[selected=true]:bg-[color-mix(in_srgb,var(--color-accent-base)_12%,var(--color-bg-raised))]";
const TITLE = "flex-1 min-w-0 truncate";
const DETAIL = "text-muted text-xs group-data-[selected=true]/item:text-fg";

export function Palette() {
  const app = useApp();
  const { mode } = useTheme();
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
      <DialogContent palette aria-describedby="pal-desc" onOpenAutoFocus={(e) => { e.preventDefault(); input.current?.focus(); }}>
        <DialogTitle className="sr-only">Command palette</DialogTitle>
        <DialogDescription id="pal-desc" className="sr-only">Type a ticket id, a view or an action. Enter runs the highlighted item.</DialogDescription>
        <Command label="Command palette" loop>
          <Command.Input ref={input} className="w-full min-h-[2.5rem] border-[0.0625rem] rounded-[var(--radius-md)] bg-surface px-[var(--space-3)] border-control" placeholder="Type a ticket id, a view or an action" />
          <Command.List className={LIST}>
            <Command.Empty className="p-3 text-xs text-muted">No match. Try a ticket id, or “inbox”.</Command.Empty>
            <Command.Group heading="Recent tickets">
              {recent.map((s) => (
                <Command.Item key={`s-${s.id}`} value={`ticket ${stepLabel(s)} ${s.id} ${STATE_WORD[s.state]}`} className={ITEM} onSelect={run(() => { app.go("inbox"); app.select(s.id); })}>
                  <StateGlyph state={s.state} pulse={false} /><span className={`${TITLE} mono`}>{stepLabel(s)}</span><span className={DETAIL}>{STATE_WORD[s.state]}</span><span className="kbd">Enter</span>
                </Command.Item>
              ))}
            </Command.Group>
            <Command.Group heading="Actions">
              {stepActions.map(({ s, a }) => (
                <Command.Item key={`a-${s.id}-${a.kind}`} value={`${a.label} ${stepLabel(s)} ${s.id} ${a.kind}`} className={ITEM} onSelect={run(() => app.ask(s, a))}>
                  <span className={TITLE}>{buttonText(a, app.canAct)} <span className="mono">{stepLabel(s)}</span></span><span className={DETAIL}>{!app.canAct ? "shows the acp command" : a.confirm ? "asks first" : "runs now"}</span>
                </Command.Item>
              ))}
              <Command.Item value="toggle theme dark light" className={ITEM} onSelect={run(() => app.chooseTheme(mode === "dark" ? "light" : "dark"))}><span className={TITLE}>Toggle theme</span><span className="kbd">t</span></Command.Item>
              <Command.Item value="toggle sidebar" className={ITEM} onSelect={run(app.toggleSidebar)}><span className={TITLE}>Toggle sidebar</span><span className="kbd">[</span></Command.Item>
              <Command.Item value="keyboard shortcuts help" className={ITEM} onSelect={run(() => app.setShortcutsOpen(true))}><span className={TITLE}>Keyboard shortcuts</span><span className="kbd">?</span></Command.Item>
              <Command.Item value="clear filters reset" className={ITEM} onSelect={run(app.clearView)}><span className={TITLE}>Clear filters</span></Command.Item>
            </Command.Group>
            <Command.Group heading="Go to">
              {GO.map((g) => (
                <Command.Item key={g.route} value={g.label} className={ITEM} onSelect={run(() => app.go(g.route))}><span className={TITLE}>{g.label}</span><span className="kbd">{g.keys}</span></Command.Item>
              ))}
            </Command.Group>
            {families.length > 0 ? (
              <Command.Group heading="Filter">
                {families.map((f) => (
                  <Command.Item key={f} value={`filter provider ${f}`} className={ITEM} onSelect={run(() => app.setView({ provider: f }))}><span className={TITLE}>Only {f}</span></Command.Item>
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
