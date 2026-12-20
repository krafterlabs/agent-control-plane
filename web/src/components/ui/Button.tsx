import type { ButtonHTMLAttributes } from "react";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "quiet";
  size?: "sm";
  busy?: boolean;
};

export function Button({ variant, size, busy = false, className, disabled, children, ...rest }: Props) {
  const cls = ["btn", variant, size, className].filter(Boolean).join(" ");
  return (
    <button type="button" className={cls} disabled={disabled || busy} aria-busy={busy || undefined} {...rest}>
      {children}
    </button>
  );
}
