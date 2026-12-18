import { cn } from "@/lib/utils";

export type SegmentOption<T extends string> = {
  value: T;
  label: string;
};

type SegmentedControlProps<T extends string> = {
  label: string;
  value: T;
  options: SegmentOption<T>[];
  onChange: (value: T) => void;
  className?: string;
};

export function SegmentedControl<T extends string>({
  label,
  value,
  options,
  onChange,
  className,
}: SegmentedControlProps<T>) {
  return (
    <div className={className}>
      <div className="px-2 pt-2 text-xs text-muted-foreground">{label}</div>
      <div
        role="group"
        aria-label={label}
        className="mt-2 grid grid-flow-col auto-cols-fr gap-0.5 rounded-[var(--radius-ctl)] border border-border bg-accent p-[3px]"
      >
        {options.map((opt) => (
          <button
            key={opt.value}
            type="button"
            aria-pressed={value === opt.value}
            onClick={() => onChange(opt.value)}
            className={cn(
              "rounded-md border-0 bg-transparent px-0 py-1.5 text-xs text-muted-foreground transition-colors",
              value === opt.value &&
                "bg-card font-semibold text-foreground shadow-[inset_0_0_0_1px_var(--border)]",
            )}
          >
            {opt.label}
          </button>
        ))}
      </div>
    </div>
  );
}