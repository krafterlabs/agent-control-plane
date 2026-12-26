import * as DialogPrimitive from "@radix-ui/react-dialog";
import * as React from "react";

const cn = (base: string, extra?: string) => (extra ? `${base} ${extra}` : base);

const OVERLAY = "fixed inset-0 z-[70] bg-[color-mix(in_srgb,var(--color-bg-base)_65%,transparent)]";
const FRAME = "fixed z-[71] left-1/2 -translate-x-1/2 max-h-[76vh] overflow-auto bg-raised text-fg border-[0.0625rem] border-line rounded-[var(--radius-xl)] shadow-[var(--shadow-md)] flex flex-col gap-[var(--space-3)]";
const DIALOG = "top-[14vh] w-[min(32.5rem,calc(100vw-2*var(--space-4)))] p-[var(--space-6)]";
const PALETTE = "top-[12vh] w-[min(37.5rem,calc(100vw-2*var(--space-4)))] p-[var(--space-4)]";

export const Dialog = DialogPrimitive.Root;

let lastOutside: HTMLElement | null = null;
document.addEventListener("focusin", (e) => {
  const el = e.target as HTMLElement;
  if (!el.closest('[role="dialog"],[role="alertdialog"],[role="menu"]')) lastOutside = el;
});

function restoreFocus(e: Event) {
  e.preventDefault();
  (lastOutside?.isConnected ? lastOutside : document.getElementById("main"))?.focus();
}
const DialogPortal = DialogPrimitive.Portal;

export const DialogOverlay = React.forwardRef<
  React.ElementRef<typeof DialogPrimitive.Overlay>,
  React.ComponentPropsWithoutRef<typeof DialogPrimitive.Overlay>
>(({ className, ...props }, ref) => (
  <DialogPrimitive.Overlay ref={ref} className={cn(OVERLAY, className)} {...props} />
));
DialogOverlay.displayName = DialogPrimitive.Overlay.displayName;

export const DialogContent = React.forwardRef<
  React.ElementRef<typeof DialogPrimitive.Content>,
  React.ComponentPropsWithoutRef<typeof DialogPrimitive.Content> & { palette?: boolean }
>(({ className, children, palette, ...props }, ref) => (
  <DialogPortal>
    <DialogOverlay />
    <DialogPrimitive.Content ref={ref} className={cn(`${FRAME} ${palette ? PALETTE : DIALOG}`, className)} onCloseAutoFocus={restoreFocus} {...props}>
      {children}
    </DialogPrimitive.Content>
  </DialogPortal>
));
DialogContent.displayName = DialogPrimitive.Content.displayName;

export function DialogHeader({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("flex flex-col gap-[var(--space-1)]", className)} {...props} />;
}

export function DialogTitle({ className, ...props }: React.ComponentPropsWithoutRef<typeof DialogPrimitive.Title>) {
  return <DialogPrimitive.Title className={cn("m-0 text-lg font-semibold leading-[var(--font-lineHeight-tight)]", className)} {...props} />;
}

export function DialogDescription({ className, ...props }: React.ComponentPropsWithoutRef<typeof DialogPrimitive.Description>) {
  return <DialogPrimitive.Description className={cn("m-0 text-(length:--text) text-muted", className)} {...props} />;
}
