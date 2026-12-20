import { useState } from "react";
import { useApp } from "@/app/AppContext";
import { Button } from "@/components/ui/Button";
import { getDashboardStore } from "@/lib/store/dashboard-store";

export function RefreshQuotaButton() {
  const app = useApp();
  const [busy, setBusy] = useState(false);
  const refresh = async () => {
    setBusy(true);
    const ok = await getDashboardStore().refreshQuota();
    setBusy(false);
    app.toast(ok ? "Quota read again." : "Could not read quota. Run acp quota to see why.", ok ? "info" : "warn");
  };
  return (
    <Button size="sm" busy={busy} onClick={refresh} title="Read every agent's quota now (Claude at most once per 10 minutes)">
      {busy ? "Reading…" : "Refresh"}
    </Button>
  );
}
