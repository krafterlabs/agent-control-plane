import type { ReactNode } from "react";

export function CmdLine({ command, children }: { command: string; children?: ReactNode }) {
  return (
    <div className="my-2 flex items-center gap-2 rounded-md border-[0.0625rem] border-line bg-surface px-3 py-2">
      <code className="min-w-0 flex-1 font-mono text-xs wrap-anywhere">{command}</code>
      {children}
    </div>
  );
}
