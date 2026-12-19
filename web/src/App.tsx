import { Button } from "@/components/ui/button";
import { AppShell } from "@/components/shell/AppShell";
import { useRoute } from "@/lib/theme/useRoute";

function OverviewPage() {
  return (
    <section>
      <h2 className="text-[length:var(--text-lg)] font-semibold tracking-tight">
        Overview
      </h2>
      <p className="mt-2 max-w-prose text-muted-foreground">
        Bento summary and live agents land here in a later ticket.
      </p>
      <Button type="button" className="mt-6">
        Continue
      </Button>
    </section>
  );
}

function PipelinePage() {
  return (
    <section>
      <h2 className="text-[length:var(--text-lg)] font-semibold tracking-tight">
        Pipeline
      </h2>
      <p className="mt-2 max-w-prose text-muted-foreground">
        The time-scaled pipeline canvas will replace this placeholder.
      </p>
    </section>
  );
}

export default function App() {
  const { route } = useRoute();
  return (
    <AppShell
      status={{ running: 2, waiting: 1, queued: 3, blocked: 0 }}
      connection="live"
    >
      {route === "pipeline" ? <PipelinePage /> : <OverviewPage />}
    </AppShell>
  );
}