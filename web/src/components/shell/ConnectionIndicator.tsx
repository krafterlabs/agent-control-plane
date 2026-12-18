import { cn } from "@/lib/utils";

export type ConnectionState = "live" | "reconnecting" | "offline";

type ConnectionIndicatorProps = {
  state: ConnectionState;
  detail?: string;
};

export function ConnectionIndicator({
  state,
  detail = "127.0.0.1:6900",
}: ConnectionIndicatorProps) {
  const label =
    state === "live"
      ? `Live on ${detail}`
      : state === "reconnecting"
        ? `Reconnecting to ${detail}`
        : `Offline from ${detail}`;

  return (
    <div className="flex items-center gap-2 px-2 py-2 text-xs text-muted-foreground">
      <span
        className={cn(
          "inline-block size-2 rounded-full bg-[var(--color-run)]",
          state === "live" && "motion-safe:animate-pulse-soft",
          state === "reconnecting" && "bg-[var(--color-wait)]",
          state === "offline" && "bg-[var(--color-block)]",
        )}
        aria-hidden
      />
      <span>{label}</span>
    </div>
  );
}