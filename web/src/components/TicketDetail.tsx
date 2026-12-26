import { useEffect, useState } from "react";
import { useApp } from "@/app/AppContext";
import { ticketDetail } from "@/lib/api/actions";

const HEAD = "mt-4 mb-2 text-xs font-semibold tracking-[.04em] text-muted uppercase";

export function TicketDetail({ ticket }: { ticket: string }) {
  const { canAct } = useApp();
  const [detail, setDetail] = useState<{ brief: string; report: string } | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    if (!canAct) return;
    let current = true;
    ticketDetail(ticket).then(
      (d) => current && setDetail(d),
      (e: unknown) => current && setError(e instanceof Error ? e.message : "no answer"),
    );
    return () => {
      current = false;
    };
  }, [canAct, ticket]);
  if (!canAct) return <p className="muted text-(length:--text)">To read the brief and report, run <code className="mono">acp dashboard --actions</code> and open the link it prints.</p>;
  if (error) return <p className="muted text-(length:--text)" role="alert">Could not read the brief and report: {error}</p>;
  if (!detail) return <p className="muted text-(length:--text)">Reading the brief and report…</p>;
  return (
    <>
      {(["brief", "report"] as const).map((key) => (
        <section key={key}>
          <h3 className={HEAD}>{key === "brief" ? "Brief" : "Report"}</h3>
          {detail[key] ? <pre className="detail" tabIndex={0}>{detail[key]}</pre> : <p className="muted text-(length:--text)">No {key} recorded.</p>}
        </section>
      ))}
    </>
  );
}
