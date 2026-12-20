import type { ReactNode } from "react";

type Props = {
  title: string;
  detail?: ReactNode;
  tone?: "info" | "error";
  children?: ReactNode;
};

export function StatePanel({ title, detail, tone = "info", children }: Props) {
  return (
    <section role={tone === "error" ? "alert" : undefined} data-tone={tone} className="m-auto flex w-full max-w-xl flex-col items-center gap-3 px-6 py-16 text-center">
      <h2 className={`m-0 text-lg font-semibold ${tone === "error" ? "text-bad" : "text-fg"}`}>{title}</h2>
      {detail ? <p className="m-0 text-sm text-muted">{detail}</p> : null}
      {children}
    </section>
  );
}
