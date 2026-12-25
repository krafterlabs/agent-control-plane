import { readFileSync } from "node:fs";
import path from "node:path";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { parseGraph } from "@/lib/api/parse-graph";
import { parseState } from "@/lib/api/parse-state";
import { TESTDATA } from "@/lib/api/testdata-path";
import type { DashboardSnapshot } from "@/lib/store/dashboard-store";

const read = (f: string) => JSON.parse(readFileSync(path.join(TESTDATA, f), "utf8"));
const base: DashboardSnapshot = {
  state: parseState(read("state.json")).state,
  graph: parseGraph(read("graph.json")).graph,
  events: [],
  connection: { kind: "live" },
  error: null,
  droppedParseRecords: 0,
};
let snapshot: DashboardSnapshot = base;

vi.mock("@/lib/store/dashboard-store", () => ({
  useDashboardStore: () => snapshot,
  getDashboardStore: () => ({ retry: async () => undefined, start: () => undefined, stop: () => undefined, subscribe: () => () => undefined, getSnapshot: () => snapshot }),
}));

import App from "./App";

beforeEach(() => {
  snapshot = base;
  window.localStorage.clear();
  window.location.hash = "#/inbox";
  Object.defineProperty(window, "innerWidth", { value: 1440, configurable: true });
});
afterEach(cleanup);

describe("Inbox", () => {
  it("groups steps by state with the ones that need a human first", () => {
    render(<App />);
    const groups = screen.getAllByRole("button", { expanded: true }).map((h) => h.textContent ?? "");
    expect(groups[0]).toContain("Needs you");
    expect(groups[1]).toContain("Blocked");
    expect(screen.getByText("1 step needs you, 1 blocked. 2 running.")).toBeInTheDocument();
  });

  it("does not say nothing needs you while a step is blocked", () => {
    snapshot = { ...base, state: { ...base.state!, tickets: base.state!.tickets.filter((t) => t.state !== "reported") } };
    render(<App />);
    expect(screen.getByText("Blocked", { selector: "span" })).toBeInTheDocument();
    expect(screen.queryByText("Nothing needs you. Agents will ask here.")).not.toBeInTheDocument();
  });

  it("shows the sidebar badge with the attention count", () => {
    render(<App />);
    expect(screen.getByLabelText("2 need attention")).toBeInTheDocument();
  });

  it("offers the row action and shows the real acp command instead of acting", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(screen.getByRole("button", { name: "Accept" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText("acp close pricing-config")).toBeInTheDocument();
    expect(within(dialog).getByText(/read-only/)).toBeInTheDocument();
  });

  it("acts from the page when the dashboard allows it", async () => {
    const user = userEvent.setup();
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    const fetchMock = vi.fn(async (url: string) => new Response(JSON.stringify(url === "/api/actions" ? { enabled: true } : { ok: true })));
    vi.stubGlobal("fetch", fetchMock);
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    await user.click(screen.getByRole("button", { name: "Accept" }));
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Accept" }));
    expect(fetchMock).toHaveBeenLastCalledWith("/api/do", expect.objectContaining({ body: JSON.stringify({ action: "accept", ticket: "pricing-config", text: "" }) }));
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });

  it("filters by the state tabs and shows a removable tag", async () => {
    const user = userEvent.setup();
    render(<App />);
    const filters = within(screen.getByRole("group", { name: "State" }));
    expect(filters.getByRole("button", { name: /^All/ })).toHaveAttribute("aria-pressed", "true");
    await user.click(filters.getByRole("button", { name: /^Blocked/ }));
    expect(filters.getByRole("button", { name: /^Blocked/ })).toHaveAttribute("aria-pressed", "true");
    expect(filters.getByRole("button", { name: /^All/ })).toHaveAttribute("aria-pressed", "false");
    expect(screen.queryByRole("tab")).not.toBeInTheDocument();
    expect(screen.queryByText("pricing-config")).not.toBeInTheDocument();
    expect(screen.getByText("cost-column")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Remove filter Blocked" }));
    expect(screen.getByText("pricing-config")).toBeInTheDocument();
    await user.click(filters.getByRole("button", { name: /^Blocked/ }));
    await user.click(filters.getByRole("button", { name: /^Blocked/ }));
    expect(filters.getByRole("button", { name: /^All/ })).toHaveAttribute("aria-pressed", "true");
  });

  it("warns when a provider is past the ceiling ACP sends, and marks it on the bar", () => {
    render(<App />);
    expect(screen.getByText("claude is past its weekly ceiling.")).toBeInTheDocument();
    expect(screen.getByText("76% of weekly, ceiling 70%. New claude work waits.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "View usage" })).toBeInTheDocument();
  });

  it("warns on battery while steps run, using the words ACP sends", () => {
    const power = { on_battery: true, warn: true, keep_awake: "ask", detail: "on battery with keep_awake ask" };
    snapshot = { ...base, state: base.state ? { ...base.state, power } : null };
    render(<App />);
    expect(screen.getByText("This computer is on battery.")).toBeInTheDocument();
    expect(screen.getByText("on battery with keep_awake ask")).toBeInTheDocument();
  });

  it("shows no battery warning when ACP keeps the computer awake", () => {
    const power = { on_battery: true, warn: false, keep_awake: "yes", detail: "kept awake" };
    snapshot = { ...base, state: base.state ? { ...base.state, power } : null };
    render(<App />);
    expect(screen.queryByText("This computer is on battery.")).not.toBeInTheDocument();
  });

  it("starts with Done folded", () => {
    render(<App />);
    expect(screen.getByRole("button", { name: /^Done/, expanded: false })).toBeInTheDocument();
    expect(screen.queryByText("legacy-drop")).not.toBeInTheDocument();
  });

  it("opens the inspector with only fields ACP provides", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(screen.getByRole("button", { name: /^pricing-config, Needs you/ }));
    const insp = screen.getByRole("complementary", { name: "Details of pricing-config" });
    expect(within(insp).getByText("Write scope")).toBeInTheDocument();
    expect(within(insp).queryByText("Context window")).not.toBeInTheDocument();
    expect(within(insp).queryByText("Cost")).not.toBeInTheDocument();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("complementary", { name: /Details of/ })).not.toBeInTheDocument();
  });
});

describe("states", () => {
  it("shows skeletons while loading", () => {
    snapshot = { ...base, state: null, graph: null };
    render(<App />);
    expect(screen.getByLabelText("Loading")).toBeInTheDocument();
  });

  it("explains an empty run and offers the command", () => {
    snapshot = { ...base, state: { ...base.state!, tickets: [] } };
    render(<App />);
    expect(screen.getByText("No ACP run is active.", { selector: "h2" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Copy" })).toBeInTheDocument();
  });

  it("keeps data on screen, says it is stale and disables actions when disconnected", () => {
    snapshot = { ...base, connection: { kind: "offline" } };
    render(<App />);
    expect(screen.getByRole("alert")).toHaveTextContent(/Lost connection to ACP/);
    expect(screen.getByRole("button", { name: "Accept" })).toBeDisabled();
    expect(screen.getByText("pricing-config")).toBeInTheDocument();
  });

  it("shows a plain error with a retry when nothing loaded", () => {
    snapshot = { ...base, state: null, graph: null, error: new Error("x") };
    render(<App />);
    expect(screen.getByRole("alert")).toHaveTextContent("ACP is not answering.");
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });
});

describe("ledger history with no active run", () => {
  const finished = () => {
    const tickets = base.state!.tickets.filter((t) => t.state === "closed" || t.state === "dropped");
    snapshot = { ...base, graph: null, state: { ...base.state!, tickets, counts: { closed: 1, dropped: 1 } } };
  };

  it("keeps finished steps in the inbox behind the Done group", async () => {
    const user = userEvent.setup();
    finished();
    render(<App />);
    expect(screen.queryByText("No ACP run is active.", { selector: "h2" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: /^Done/, expanded: false }));
    expect(screen.getByText("legacy-drop")).toBeInTheDocument();
    expect(screen.getByText("review-watch")).toBeInTheDocument();
  });

  it("lists finished steps in the ledger", () => {
    finished();
    window.location.hash = "#/ledger";
    render(<App />);
    expect(screen.getByRole("button", { name: "legacy-drop" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "review-watch" })).toBeInTheDocument();
  });

  it("draws finished steps on the run map", async () => {
    finished();
    window.location.hash = "#/pipeline";
    render(<App />);
    expect(await screen.findByRole("button", { name: /^legacy-drop, Done/ })).toBeInTheDocument();
  });
});

describe("keyboard and palette", () => {
  it("opens the palette with Ctrl+K and lists recent steps, actions and views", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("{Control>}k{/Control}");
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByText("Recent steps")).toBeInTheDocument();
    expect(within(dialog).getByText("Go to Pipeline")).toBeInTheDocument();
  });

  it("goes to a view with g then p", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("gp");
    expect(window.location.hash).toBe("#/pipeline");
    expect(await screen.findByRole("application", { name: /Run map/ })).toBeInTheDocument();
  });

  it("lists shortcuts with ?", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("?");
    expect(await screen.findByText("Keyboard shortcuts")).toBeInTheDocument();
  });

  it("remembers the sidebar and view choices", async () => {
    const user = userEvent.setup();
    const { unmount } = render(<App />);
    await user.click(within(screen.getByRole("group", { name: "State" })).getByRole("button", { name: /^Running/ }));
    unmount();
    render(<App />);
    expect(within(screen.getByRole("group", { name: "State" })).getByRole("button", { name: /^Running/ })).toHaveAttribute("aria-pressed", "true");
  });
});

describe("notifications", () => {
  it("is on by default and can be switched off and remembered", async () => {
    const user = userEvent.setup();
    const { unmount } = render(<App />);
    await user.click(screen.getByRole("button", { name: /^Settings/ }));
    const box = await screen.findByRole("checkbox", { name: "Browser notifications" });
    expect(box).toBeChecked();
    await user.click(box);
    expect(box).not.toBeChecked();
    unmount();
    render(<App />);
    expect(await screen.findByRole("checkbox", { name: "Browser notifications" })).not.toBeChecked();
  });
});

describe("run map keyboard", () => {
  it("moves from a step to one that waits on it with the arrow keys", async () => {
    const user = userEvent.setup();
    window.location.hash = "#/pipeline";
    render(<App />);
    const from = await screen.findByRole("button", { name: /^pricing-config, Needs you/ });
    from.focus();
    await user.keyboard("{ArrowRight}");
    await new Promise((r) => setTimeout(r, 20));
    expect(document.activeElement?.getAttribute("data-node")).toBe("grok-session-usage");
  });
});

describe("focus and sorting", () => {
  it("returns focus to the row that opened the inspector when it closes", async () => {
    const user = userEvent.setup();
    render(<App />);
    const row = screen.getByRole("button", { name: /^cost-column, Blocked/ });
    await user.click(row);
    await user.keyboard("{Escape}");
    await new Promise((r) => setTimeout(r, 20));
    expect(document.activeElement).toBe(row);
  });

  it("sorts the ledger by start time, with steps that have none last and by id", async () => {
    const user = userEvent.setup();
    window.location.hash = "#/ledger";
    render(<App />);
    await user.click(screen.getByRole("button", { name: "Started" }));
    const ids = screen.getAllByRole("row").slice(1).map((r) => r.querySelector("td")?.textContent ?? "");
    expect(ids).toEqual(["legacy-drop", "review-watch", "pricing-config", "session-join", "grok-session-usage", "claude-review", "cost-column", "docs-dashboard"]);
  });
});

describe("review fixes", () => {
  it("keeps the current view when the skip link is used", async () => {
    const user = userEvent.setup();
    window.location.hash = "#/usage";
    render(<App />);
    await user.click(screen.getByRole("link", { name: "Skip to content" }));
    expect(window.location.hash).toBe("#/usage");
    expect(document.activeElement?.id).toBe("main");
  });

  it("does not let an empty message be copied as a command to send", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(screen.getByRole("button", { name: /^session-join, Running/ }));
    await user.click(screen.getByRole("button", { name: "Send message" }));
    const dialog = await screen.findByRole("dialog");
    expect(within(dialog).getByRole("button", { name: "Copy command" })).toBeDisabled();
    await user.type(within(dialog).getByRole("textbox"), "hello");
    expect(within(dialog).getByRole("button", { name: "Copy command" })).toBeEnabled();
  });

  it("labels the five-hour meters as five-hour", () => {
    window.location.hash = "#/usage";
    render(<App />);
    expect(screen.getAllByRole("meter", { name: /five-hour use/ }).length).toBeGreaterThan(0);
  });
});

describe("web fixes", () => {
  it("shows at-ceiling on the five-hour and Sonnet meters", () => {
    const at = { recorded_at: "2026-12-21T10:00:00Z", expires_at: "2026-12-28T10:00:00Z", provider: "codex", percent: 95, ceiling_pct: 90 };
    snapshot = { ...base, state: { ...base.state!, quota: [{ ...at, pool: "five_hour" }, { ...at, pool: "seven_day_sonnet" }] } };
    window.location.hash = "#/usage";
    render(<App />);
    for (const name of ["codex five-hour use", "codex · Sonnet weekly use"]) {
      expect(screen.getByRole("meter", { name }).closest(".meter")).toHaveTextContent("Past ceiling");
    }
  });

  it("stops the run timer and drops the now line for finished history", () => {
    const tickets = base.state!.tickets
      .filter((t) => t.state === "closed" || t.state === "dropped")
      .map((t) => ({ ...t, started_at: "2026-12-01T10:00:00Z", ended_at: "2026-12-01T10:05:00Z" }));
    snapshot = { ...base, graph: null, state: { ...base.state!, tickets } };
    window.location.hash = "#/pipeline";
    const { container } = render(<App />);
    expect(screen.getByText("Run", { selector: "span" })).toHaveTextContent(/^Run 5 min$/);
    expect(container.querySelector(".nowline")).toBeNull();
  });

  it("keeps keyboard focus when an empty pressed state filter goes away", async () => {
    const user = userEvent.setup();
    const view = render(<App />);
    const filters = () => within(screen.getByRole("group", { name: "State" }));
    await user.click(filters().getByRole("button", { name: /^Blocked/ }));
    snapshot = { ...base, state: { ...base.state!, tickets: base.state!.tickets.filter((t) => !["blocked", "uncertain", "failed"].includes(t.state)) } };
    view.rerender(<App />);
    filters().getByRole("button", { name: /^Blocked 0/ }).focus();
    await user.keyboard("{Enter}");
    expect(filters().queryByRole("button", { name: /^Blocked/ })).not.toBeInTheDocument();
    expect(document.activeElement).toBe(filters().getByRole("button", { name: /^All/ }));
  });
});

describe("other views", () => {
  it("lists every step in the ledger and says what happened", () => {
    window.location.hash = "#/ledger";
    render(<App />);
    expect(screen.getByRole("table")).toBeInTheDocument();
    expect(screen.getByText("What happened")).toBeInTheDocument();
  });

  it("shows the Sonnet week in usage under its own name", () => {
    const row = { provider: "claude", pool: "seven_day_sonnet", percent: 33, recorded_at: "2026-12-21T10:00:00Z", expires_at: "2026-12-28T10:00:00Z" };
    snapshot = { ...base, state: base.state ? { ...base.state, quota: [...base.state.quota, row] } : null };
    window.location.hash = "#/usage";
    render(<App />);
    expect(screen.getByRole("meter", { name: "claude · Sonnet weekly use" })).toHaveAttribute("aria-valuenow", "33");
  });

  it("shows quota in usage and says when no cost is known", () => {
    window.location.hash = "#/usage";
    render(<App />);
    expect(screen.getAllByText(/76%/).length).toBeGreaterThan(0);
    expect(screen.getByText(/No token counts yet/)).toBeInTheDocument();
  });
});

describe("Pipeline", () => {
  it("draws each dependency line with an arrowhead", () => {
    window.location.hash = "#/pipeline";
    render(<App />);
    const edges = [...document.querySelectorAll("path.edge")];
    expect(edges.length).toBeGreaterThan(0);
    for (const edge of edges) expect(edge.getAttribute("marker-end")).toBe("url(#edge-arrow)");
    expect(document.getElementById("edge-arrow")).not.toBeNull();
  });
});

describe("usability", () => {
  it("offers a command that works from a fresh terminal on an empty run", () => {
    snapshot = { ...base, state: { ...base.state!, tickets: [] }, graph: { ...base.graph!, nodes: [] } };
    render(<App />);
    expect(screen.getAllByText('acp role orchestrator && acp launch code-reviewer --text "Review the latest change"').length).toBeGreaterThan(0);
  });

  it("says no quota is recorded when no provider has a weekly reading", () => {
    snapshot = { ...base, state: { ...base.state!, quota: base.state!.quota.filter((q) => q.pool === "five_hour") } };
    render(<App />);
    expect(screen.getByText("ACP has not recorded any weekly quota yet.")).toBeInTheDocument();
  });

  it("puts the ceiling alert above the summary tiles", () => {
    render(<App />);
    const alert = screen.getByText("claude is past its weekly ceiling.");
    expect(alert.compareDocumentPosition(screen.getByText("Queue")) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("words an activity event as a sentence", () => {
    window.location.hash = "#/ledger";
    snapshot = { ...base, events: [{ time: "2026-12-18T12:44:00Z", ticket: "session-join", name: "session-join", kind: "activity", from: "", to: "working" }] };
    render(<App />);
    expect(screen.getByText(/is working/)).toBeInTheDocument();
  });
});

describe("new ticket", () => {
  it("does not stay recurring after a scheduled ticket", async () => {
    const user = userEvent.setup();
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify({ ok: true, enabled: true }), { status: 200 })));
    render(<App />);
    await user.click((await screen.findAllByRole("button", { name: "New ticket" }))[0]!);
    await user.type(screen.getByLabelText("What should be done"), "audit");
    await user.type(screen.getByLabelText("Folder (full path)"), "/w");
    await user.selectOptions(screen.getByLabelText("Repeat"), "24h");
    await user.type(screen.getByLabelText(/^Name/), "nightly");
    await user.click(screen.getByRole("button", { name: "Start ticket" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    await user.click(screen.getAllByRole("button", { name: "New ticket" })[0]!);
    expect(screen.getByLabelText("Repeat")).toHaveValue("");
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });
});
