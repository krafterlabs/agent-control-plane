import { useEffect, type RefObject } from "react";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type { Density, ThemeMode } from "@/lib/theme/constants";
import type { AppRoute } from "@/lib/theme/useRoute";

type CommandPaletteProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  commandTriggerRef: RefObject<HTMLButtonElement | null>;
  onNavigate: (route: AppRoute) => void;
  onModeChange: (mode: ThemeMode) => void;
  onDensityChange: (density: Density) => void;
};

export function CommandPalette({
  open,
  onOpenChange,
  commandTriggerRef,
  onNavigate,
  onModeChange,
  onDensityChange,
}: CommandPaletteProps) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        onOpenChange(true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onOpenChange]);

  const run = (fn: () => void) => {
    fn();
    onOpenChange(false);
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        aria-describedby={undefined}
        onCloseAutoFocus={(e) => {
          e.preventDefault();
          commandTriggerRef.current?.focus();
        }}
      >
        <DialogHeader>
          <DialogTitle>Command palette</DialogTitle>
        </DialogHeader>
        <Command label="Command palette">
          <CommandInput placeholder="Type a command…" />
          <CommandList>
            <CommandEmpty>No results.</CommandEmpty>
            <CommandGroup heading="Navigate">
              <CommandItem onSelect={() => run(() => onNavigate("overview"))}>
                Go to Overview
              </CommandItem>
              <CommandItem onSelect={() => run(() => onNavigate("pipeline"))}>
                Go to Pipeline
              </CommandItem>
            </CommandGroup>
            <CommandGroup heading="Theme">
              <CommandItem onSelect={() => run(() => onModeChange("light"))}>
                Theme light
              </CommandItem>
              <CommandItem onSelect={() => run(() => onModeChange("dark"))}>
                Theme dark
              </CommandItem>
              <CommandItem onSelect={() => run(() => onModeChange("auto"))}>
                Theme auto
              </CommandItem>
            </CommandGroup>
            <CommandGroup heading="Density">
              <CommandItem
                onSelect={() => run(() => onDensityChange("comfortable"))}
              >
                Density comfortable
              </CommandItem>
              <CommandItem onSelect={() => run(() => onDensityChange("compact"))}>
                Density compact
              </CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>
      </DialogContent>
    </Dialog>
  );
}