import { Search } from "lucide-react";
import { cn } from "@/lib/utils";

export type StatusCounts = {
  running: number;
  waiting: number;
  queued: number;
  blocked: number;
};

type TopBarProps = {
  title: string;
  status: StatusCounts;
  onCommandOpen: () => void;
  commandTriggerRef: React.RefObject<HTMLButtonElement | null>;
};

function StatusPill({
  word,
  count,
  tone,
}: {
  word: string;
  count: number;
  tone: "run" | "wait" | "block" | "pause";
}) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 rounded-[var(--radius-pill)] border border-border bg-card px-2.5 py-1 text-xs text-muted-foreground",
      )}
    >
      <span
        className={cn(
          "inline-flex items-center gap-1 font-semibold",
          tone === "run" && "text-[var(--color-run)]",
          tone === "wait" && "text-[var(--color-wait)]",
          tone === "block" && "text-[var(--color-block)]",
          tone === "pause" && "text-[var(--color-pause)]",
        )}
        aria-hidden
      >
        <span className="size-2 rounded-full bg-current" />
        {word}
      </span>
      <b className="font-semibold text-foreground">{count}</b>
    </span>
  );
}

export function TopBar({
  title,
  status,
  onCommandOpen,
  commandTriggerRef,
}: TopBarProps) {
  const isMac =
    typeof navigator !== "undefined" &&
    /Mac|iPhone|iPad/.test(navigator.platform);
  const hint = isMac ? "⌘K" : "Ctrl+K";

  return (
    <header
      className="sticky top-0 z-10 flex flex-wrap items-center gap-4 border-b border-border px-6 py-4 backdrop-blur-md"
      style={{
        background: "color-mix(in srgb, var(--background) 86%, transparent)",
      }}
    >
      <h1 className="m-0 text-[length:var(--text-lg)] font-bold tracking-tight">
        {title}
      </h1>
      <div className="flex flex-wrap gap-2" aria-label="Ticket status summary">
        <StatusPill word="Running" count={status.running} tone="run" />
        <StatusPill word="Waiting on you" count={status.waiting} tone="wait" />
        <StatusPill word="Queued" count={status.queued} tone="pause" />
        <StatusPill word="Blocked" count={status.blocked} tone="block" />
      </div>
      <button
        ref={commandTriggerRef}
        type="button"
        className="cmd-trigger ml-auto hidden min-w-[250px] items-center gap-3 rounded-[var(--radius-ctl)] border border-border bg-card px-3 py-1.5 text-sm text-muted-foreground min-[900px]:flex"
        onClick={onCommandOpen}
        aria-label="Command palette"
      >
        <Search className="size-4 shrink-0" aria-hidden />
        Jump to a screen or setting
        <kbd className="ml-auto rounded border border-border px-1.5 text-xs font-sans">
          {hint}
        </kbd>
      </button>
    </header>
  );
}