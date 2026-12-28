import { readFileSync } from "node:fs";
import path from "node:path";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { parseState } from "@/lib/api/parse-state";
import { TESTDATA } from "@/lib/api/testdata-path";
import { loadPrefs, savePrefs } from "@/lib/prefs";
import type { DashboardSnapshot } from "@/lib/store/dashboard-store";

const read = (f: string) => JSON.parse(readFileSync(path.join(TESTDATA, f), "utf8"));
const base: DashboardSnapshot = {
  state: parseState(read("state.json")).state,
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
    expect(screen.getByText("1 ticket needs you, 1 blocked. 2 running.")).toBeInTheDocument();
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
    await user.click(screen.getByRole("button", { name: "Accept…" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText("acp close pricing-config")).toBeInTheDocument();
    expect(within(dialog).getByText(/read-only/)).toBeInTheDocument();
  });

  it("lists what happened newest first, whatever order it arrived in", () => {
    window.location.hash = "#/ledger";
    const at = (day: number, ticket: string) => ({ time: `2026-12-${day}T12:00:00Z`, ticket, name: ticket, kind: "state" as const, from: "running", to: "failed" });
    snapshot = { ...base, events: [at(10, "old-one"), at(20, "new-one")] };
    render(<App />);
    const lines = within(screen.getByRole("heading", { name: "What happened" }).nextElementSibling as HTMLElement).getAllByRole("listitem");
    expect(lines[0]).toHaveTextContent("new-one");
  });

  it("drops a confirm when the ticket has moved on", async () => {
    const user = userEvent.setup();
    const view = render(<App />);
    await user.click(screen.getByRole("button", { name: "Accept…" }));
    await screen.findByRole("alertdialog");
    withState({ tickets: tweak("pricing-config", { state: "closed" }) });
    view.rerender(<App />);
    expect(screen.queryByRole("alertdialog")).not.toBeInTheDocument();
  });

  it("says it is read only and how to turn the buttons on", async () => {
    render(<App />);
    expect(await screen.findByRole("note")).toHaveTextContent("Read only: accept, pause, resume, stop, send and new tickets are off.");
    expect(screen.getByRole("note")).toHaveTextContent("acp dashboard --actions");
  });

  it("puts send, stop and pause on the row when the dashboard allows actions", async () => {
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    vi.stubGlobal("fetch", vi.fn(async (url: string) => new Response(JSON.stringify(url === "/api/actions" ? { enabled: true } : { ok: true }))));
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    for (const name of ["Send message", "Stop", "Pause"]) {
      expect(screen.getAllByRole("button", { name }).length).toBeGreaterThan(0);
    }
    expect(screen.queryByRole("note")).not.toBeInTheDocument();
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });

  it("acts from the page when the dashboard allows it", async () => {
    const user = userEvent.setup();
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    const fetchMock = vi.fn(async (url: string) => new Response(JSON.stringify(url === "/api/actions" ? { enabled: true } : { ok: true })));
    vi.stubGlobal("fetch", fetchMock);
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    await user.click(screen.getByRole("button", { name: "Review" }));
    await user.click(within(screen.getByRole("complementary", { name: /^Details of/ })).getByRole("button", { name: "Accept" }));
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
    snapshot = { ...base, state: null };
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
    expect(screen.getByRole("button", { name: "Accept…" })).toBeDisabled();
    expect(screen.getByText("pricing-config")).toBeInTheDocument();
  });

  it("shows a plain error with a retry when nothing loaded", () => {
    snapshot = { ...base, state: null, error: new Error("x") };
    render(<App />);
    expect(screen.getByRole("alert")).toHaveTextContent("ACP is not answering.");
    expect(screen.getByRole("button", { name: "Retry" })).toBeInTheDocument();
  });
});

describe("ledger history with no active run", () => {
  const finished = () => {
    const tickets = base.state!.tickets.filter((t) => t.state === "closed" || t.state === "dropped");
    snapshot = { ...base, state: { ...base.state!, tickets, counts: { closed: 1, dropped: 1 } } };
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
    expect(within(dialog).getByText("Recent tickets")).toBeInTheDocument();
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
    await user.click(screen.getByRole("button", { name: "Send message…" }));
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
    snapshot = { ...base, state: { ...base.state!, tickets } };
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

describe("a canvas that appears with the first ticket", () => {
  it("still handles the wheel", () => {
    window.location.hash = "#/pipeline";
    withState({ tickets: [] });
    const view = render(<App />);
    snapshot = { ...base };
    view.rerender(<App />);
    expect(fireEvent.wheel(screen.getByRole("application"), { deltaY: 10 })).toBe(false);
  });
});

describe("an action in flight", () => {
  afterEach(() => {
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });

  it("does not warn about its own change, and warns again after a failure", async () => {
    const user = userEvent.setup();
    let fail: (() => void) | null = null;
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    vi.stubGlobal("fetch", vi.fn((url: string) => String(url) === "/api/do"
      ? new Promise<Response>((resolve) => { fail = () => resolve(new Response(JSON.stringify({ error: "boom" }), { status: 502 })); })
      : Promise.resolve(new Response(JSON.stringify({ ok: true, enabled: true }), { status: 200 }))));
    const view = render(<App />);
    await screen.findAllByRole("button", { name: "New ticket" });
    await user.click(screen.getByRole("button", { name: "Review" }));
    await user.click(within(screen.getByRole("complementary", { name: /^Details of/ })).getByRole("button", { name: "Accept" }));
    await user.click(within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Accept" }));
    withState({ tickets: tweak("pricing-config", { state: "closed" }) });
    view.rerender(<App />);
    expect(screen.queryByText(/The ticket changed state/)).not.toBeInTheDocument();
    fail!();
    expect(await screen.findByText(/The ticket changed state/)).toBeInTheDocument();
  });
});

describe("missing data", () => {
  it("shows what ACP could not read", () => {
    withState({ degraded: "activity unavailable: locked" });
    render(<App />);
    expect(screen.getByText("ACP is missing some data: activity unavailable: locked")).toBeInTheDocument();
  });
});

describe("notifications", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("fires once for a session that starts asking", () => {
    const shown: [string, string][] = [];
    vi.stubGlobal("Notification", class { static permission = "granted"; constructor(title: string, options: { body: string }) { shown.push([title, options.body]); } });
    savePrefs({ ...loadPrefs(), notify: true });
    const view = render(<App />);
    const session = { provider: "claude", folder: "site", state: "waiting_input" as const, tool: "Edit", since: "2026-12-21T10:00:00Z" };
    withState({ agents: [session] });
    view.rerender(<App />);
    expect(shown).toEqual([["ACP: site needs you", "It asks to use Edit."]]);
    withState({ agents: [{ ...session }] });
    view.rerender(<App />);
    expect(shown).toHaveLength(1);
  });
});

describe("schedules", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("says the read failed instead of None, and retries", async () => {
    const user = userEvent.setup();
    let down = true;
    vi.stubGlobal("fetch", vi.fn(async (url: string) => new Response("[]", { status: down && String(url) === "/api/schedules" ? 502 : 200 })));
    window.location.hash = "#/settings";
    render(<App />);
    const card = () => screen.getByRole("region", { name: /Recurring tickets/ });
    expect(await within(card()).findByText("Could not read the schedules.", { exact: false })).toBeInTheDocument();
    expect(within(card()).queryByText(/^None\./)).not.toBeInTheDocument();
    down = false;
    await user.click(within(card()).getByRole("button", { name: "Try again" }));
    expect(await within(card()).findByText(/^None\./)).toBeInTheDocument();
  });
});

describe("usability", () => {
  it("offers a command that works from a fresh terminal on an empty run", () => {
    snapshot = { ...base, state: { ...base.state!, tickets: [] } };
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

const withState = (patch: Partial<NonNullable<DashboardSnapshot["state"]>>) => {
  snapshot = { ...base, state: { ...base.state!, ...patch } };
};
const tweak = (id: string, patch: object) => base.state!.tickets.map((t) => (t.id === id ? { ...t, ...patch } : t));
const asking = { state: "waiting_input", heuristic: false, tool: "Bash" };

describe("other sessions", () => {
  const agents = [
    { provider: "claude", folder: "site", state: "waiting_input" as const, tool: "Edit" },
    { provider: "codex", state: "working" as const },
    { provider: "", state: "idle" as const },
    { provider: "claude", state: "unknown" as const },
    { provider: "claude", state: "unknown" as const },
  ];

  it("lists them in the inbox and folds the silent ones into one row", () => {
    withState({ agents });
    render(<App />);
    const group = screen.getByRole("region", { name: /Other sessions/ });
    expect(within(group).getByText("site")).toBeInTheDocument();
    expect(within(group).getByText("asks to use Edit", { selector: ".what" })).toBeInTheDocument();
    expect(within(group).getByText("codex", { selector: ".id" })).toBeInTheDocument();
    expect(within(group).getByText("2 sessions with no activity yet")).toBeInTheDocument();
    expect(group.compareDocumentPosition(screen.getByRole("region", { name: /Needs you/ })) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(within(group).queryByRole("button", { name: "Accept" })).not.toBeInTheDocument();
  });

  it("shows them when there is no ticket at all", () => {
    withState({ tickets: [], agents });
    render(<App />);
    expect(screen.queryByText("No ACP run is active.", { selector: "h2" })).not.toBeInTheDocument();
    expect(screen.getByRole("region", { name: /Other sessions/ })).toBeInTheDocument();
    expect(screen.getByText("No tickets. 1 other session needs you.")).toBeInTheDocument();
    expect(document.title).toBe("(1) ACP");
  });
});

describe("a ticket that asks", () => {
  it("needs you, says what it asks, and offers no Accept", async () => {
    const user = userEvent.setup();
    withState({ tickets: tweak("session-join", { activity: asking }) });
    render(<App />);
    expect(screen.getByText("2 tickets need you, 1 blocked. 1 running.")).toBeInTheDocument();
    expect(screen.getByLabelText("3 need attention")).toBeInTheDocument();
    expect(document.title).toBe("(3) ACP");
    await user.click(screen.getByRole("button", { name: /^session-join, Needs you/ }));
    const insp = screen.getByRole("complementary", { name: "Details of session-join" });
    expect(insp).toHaveTextContent("session-join asks to use Bash. Answer it in the worker's terminal.");
    expect(within(insp).queryByRole("button", { name: "Accept" })).not.toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: "Accept…" })).toHaveLength(1);
    expect(screen.queryByText("waiting_input")).not.toBeInTheDocument();
  });
});

describe("honest reading", () => {
  it("says how many tickets could not be read", () => {
    withState({ tickets: [], unreadTickets: 2 });
    render(<App />);
    expect(screen.getByText("2 tickets could not be read.")).toBeInTheDocument();
    expect(screen.queryByText("No ACP run is active.", { selector: "h2" })).not.toBeInTheDocument();
  });

  it("does not count a failed ticket as needing attention", () => {
    withState({ tickets: tweak("cost-column", { state: "failed" }) });
    render(<App />);
    expect(screen.getByLabelText("1 need attention")).toBeInTheDocument();
    expect(screen.getByText("1 ticket needs you, 1 blocked. 2 running.")).toBeInTheDocument();
    expect(screen.getByText("cost-column")).toBeInTheDocument();
  });

  it("leaves out changes whose previous state is unknown", () => {
    window.location.hash = "#/ledger";
    snapshot = { ...base, events: [{ time: "2026-12-18T12:44:00Z", ticket: "session-join", name: "session-join", kind: "state", from: "", to: "running" }] };
    render(<App />);
    expect(screen.queryByText(/is running|to running/)).not.toBeInTheDocument();
    expect(screen.getByText(/No events since this page opened/)).toBeInTheDocument();
  });

  it("words the wait the same way in the row and the queue card", () => {
    withState({ tickets: tweak("docs-dashboard", { deps: ["session-join", "pricing-config"] }) });
    render(<App />);
    expect(screen.getAllByText("Waits for session-join, pricing-config")).toHaveLength(2);
  });

  it("draws no provider mark when there is no provider", () => {
    withState({ tickets: tweak("pricing-config", { provider: "" }) });
    render(<App />);
    const row = screen.getByRole("button", { name: /^pricing-config/ }).closest("li")!;
    expect(row.querySelector(".prov")!.textContent).toBe("");
  });

  it("names only providers in use in the run map legend", () => {
    window.location.hash = "#/pipeline";
    render(<App />);
    expect(screen.getByLabelText("Providers", { selector: "span" })).toHaveTextContent(/^◆ claude▲ grok$/);
  });

  it("gives phone rows a second line with the state and the reason", () => {
    render(<App />);
    const row = screen.getByRole("button", { name: /^pricing-config/ }).closest("li")!;
    expect(row.querySelector(".sub")!.textContent).toMatch(/^Needs you · awaiting review/);
  });

  it("shows the configured ceilings when no quota is recorded", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => new Response(JSON.stringify({ providers: { claude: { quota_ceiling_pct: 90 } } }))));
    withState({ quota: [] });
    render(<App />);
    expect(await screen.findByText(/Configured ceilings: claude 90%/)).toBeInTheDocument();
    expect(screen.queryByText(/No ceiling is configured/)).not.toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});

describe("brief and report", () => {
  it("shows both as plain text, first, when actions are on", async () => {
    const user = userEvent.setup();
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    const fetchMock = vi.fn(async (url: string, _init?: RequestInit) => new Response(JSON.stringify(url === "/api/detail" ? { brief: "<b>do it</b>", report: "done it" } : { enabled: true })));
    vi.stubGlobal("fetch", fetchMock);
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    await user.click(screen.getByRole("button", { name: /^pricing-config, Needs you/ }));
    const insp = screen.getByRole("complementary", { name: "Details of pricing-config" });
    expect(await within(insp).findByText("<b>do it</b>")).toBeInTheDocument();
    expect(within(insp).getByText("done it")).toBeInTheDocument();
    expect(within(insp).getAllByRole("heading", { level: 3 }).map((h) => h.textContent)).toEqual(["Brief", "Report", "Properties", "Activity"]);
    expect(fetchMock).toHaveBeenCalledWith("/api/detail", expect.objectContaining({ method: "POST", body: JSON.stringify({ ticket: "pricing-config" }), headers: expect.objectContaining({ "X-Acp-Code": "c0de" }) }));
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });

  it("says how to get them when actions are off", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(screen.getByRole("button", { name: /^pricing-config, Needs you/ }));
    expect(screen.getByRole("complementary", { name: "Details of pricing-config" })).toHaveTextContent("To read the brief and report, run acp dashboard --actions");
  });
});

describe("keyboard safety", () => {
  it("can switch single-key shortcuts off, keeping Ctrl+K", async () => {
    const user = userEvent.setup();
    window.location.hash = "#/settings";
    render(<App />);
    await user.click(await screen.findByRole("checkbox", { name: "Single-key shortcuts" }));
    (document.activeElement as HTMLElement).blur();
    await user.keyboard("gp?");
    expect(window.location.hash).toBe("#/settings");
    expect(screen.queryByText("Keyboard shortcuts")).not.toBeInTheDocument();
    await user.keyboard("{Control>}k{/Control}");
    expect(await screen.findByRole("dialog")).toBeInTheDocument();
  });

  it("leaves letters typed on a select alone", async () => {
    const user = userEvent.setup();
    window.location.hash = "#/settings";
    render(<App />);
    (await screen.findByRole("combobox", { name: "Theme" })).focus();
    await user.keyboard("gp");
    expect(window.location.hash).toBe("#/settings");
  });

  for (const [name, open] of [["Accept", "Accept"], ["palette", "{Control>}k{/Control}"], ["shortcuts", "?"]] as const) {
    it(`returns focus after the ${name} dialog closes`, async () => {
      const user = userEvent.setup();
      render(<App />);
      const accept = screen.getByRole("button", { name: "Accept…" });
      accept.focus();
      await user.keyboard(name === "Accept" ? "{Enter}" : open);
      await screen.findByRole(name === "Accept" ? "alertdialog" : "dialog");
      await user.keyboard("{Escape}");
      await vi.waitFor(() => expect(document.activeElement).toBe(accept));
    });
  }
});

describe("a list in use", () => {
  it("keeps its order while keyboard focus moves between rows", async () => {
    const user = userEvent.setup();
    const view = render(<App />);
    screen.getByRole("button", { name: /^pricing-config/ }).focus();
    withState({ tickets: tweak("session-join", { state: "closed" }) });
    view.rerender(<App />);
    await user.tab();
    expect(screen.getByRole("button", { name: /^session-join, Done/ })).toBeInTheDocument();
  });

  it("leaves focus in a confirm dialog opened from the palette", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("{Control>}k{/Control}");
    await user.click(await screen.findByRole("option", { name: /^Accept… pricing-config/ }));
    const dialog = await screen.findByRole("alertdialog");
    await new Promise((r) => setTimeout(r, 30));
    expect(dialog.contains(document.activeElement)).toBe(true);
  });
});

describe("console ux", () => {
  afterEach(() => {
    window.sessionStorage.clear();
    vi.unstubAllGlobals();
  });
  const allow = () => {
    window.sessionStorage.setItem("acp.actionCode", "c0de");
    const fetchMock = vi.fn(async (url: string) => new Response(JSON.stringify(url === "/api/detail" ? { brief: "b", report: "r" } : { ok: true, enabled: true })));
    vi.stubGlobal("fetch", fetchMock);
    return fetchMock;
  };
  const follows = (a: Element, b: Element) => Boolean(a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING);

  it("puts the tickets before the quota and queue tiles on a phone, and after them on a desktop", () => {
    const row = () => screen.getByRole("button", { name: /^pricing-config, / });
    const view = render(<App />);
    expect(follows(screen.getByRole("region", { name: /^Queue(?!d)/ }), row())).toBe(true);
    view.unmount();
    Object.defineProperty(window, "innerWidth", { value: 390, configurable: true });
    render(<App />);
    expect(follows(row(), screen.getByRole("region", { name: /^Queue(?!d)/ }))).toBe(true);
  });

  it("puts the decision box above the brief, the report and the properties", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.click(screen.getByRole("button", { name: /^pricing-config, Needs you/ }));
    const insp = screen.getByRole("complementary", { name: /^Details of/ });
    expect(follows(insp.querySelector(".needbox")!, within(insp).getByRole("heading", { name: "Properties" }))).toBe(true);
    expect(follows(insp.querySelector(".needbox")!, within(insp).getByText(/To read the brief/))).toBe(true);
  });

  it("opens the report from the row and does not let Enter accept", async () => {
    const user = userEvent.setup();
    allow();
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    expect(screen.queryByRole("button", { name: "Accept" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Review" }));
    await user.click(within(screen.getByRole("complementary", { name: /^Details of/ })).getByRole("button", { name: "Accept" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(dialog).not.toHaveTextContent("It has run for");
    expect(document.activeElement).toBe(within(dialog).getByRole("button", { name: "Cancel" }));
  });

  it("styles read-only actions as secondary and marks them as opening a dialog", () => {
    render(<App />);
    expect(screen.getByRole("button", { name: "Accept…" })).not.toHaveClass("primary");
  });

  it("says in the palette what an action does when actions are on", async () => {
    const user = userEvent.setup();
    allow();
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    await user.keyboard("{Control>}k{/Control}");
    expect(within(await screen.findByRole("dialog")).queryByText("shows the acp command")).not.toBeInTheDocument();
  });

  it("sends a message with Enter", async () => {
    const user = userEvent.setup();
    const fetchMock = allow();
    render(<App />);
    await screen.findByRole("button", { name: "New ticket" });
    await user.click(screen.getAllByRole("button", { name: "Send message" })[0]!);
    await user.type(within(await screen.findByRole("dialog")).getByRole("textbox"), "hello{Enter}");
    expect(fetchMock).toHaveBeenCalledWith("/api/do", expect.objectContaining({ body: JSON.stringify({ action: "send", ticket: "grok-session-usage", text: "hello" }) }));
  });

  it("keeps focus on the list when j selects, and on Close when a click opens", async () => {
    const user = userEvent.setup();
    render(<App />);
    await user.keyboard("j");
    expect(screen.getByRole("complementary", { name: /^Details of/ })).toBeInTheDocument();
    expect(document.activeElement).toHaveAccessibleName(/^pricing-config, /);
    await user.keyboard("j{Enter}");
    expect(screen.getByRole("complementary", { name: /^Details of/ })).toBeInTheDocument();
    await user.keyboard("{Escape}");
    await user.click(screen.getByRole("button", { name: /^pricing-config, / }));
    expect(document.activeElement).toHaveAccessibleName("Close details");
  });

  it("says ticket and Queued, never step or Waiting", () => {
    window.location.hash = "#/ledger";
    render(<App />);
    expect(screen.getByRole("columnheader", { name: /^Ticket/ })).toBeInTheDocument();
    expect(screen.queryByText("Waiting")).not.toBeInTheDocument();
    expect(screen.getAllByText("Queued").length).toBeGreaterThan(0);
  });

  it("says which provider crossed which line in a quota event", () => {
    window.location.hash = "#/ledger";
    snapshot = { ...base, events: [{ time: "2026-12-18T12:44:00Z", ticket: "session-join", name: "session-join", kind: "quota", from: "", to: "seven_day 76% >= weekly ceiling 70% (profile deep)" }] };
    render(<App />);
    expect(screen.getByText(/grok weekly use 76% reached the weekly ceiling 70% \(profile deep\)/)).toBeInTheDocument();
  });

  it("lets long names wrap in the ledger and usage", () => {
    window.location.hash = "#/ledger";
    const ledger = render(<App />);
    expect(screen.getByRole("button", { name: "docs-dashboard" })).toHaveClass("name");
    ledger.unmount();
    window.location.hash = "#/usage";
    render(<App />);
    expect(screen.getByRole("button", { name: "docs-dashboard" })).toHaveClass("name");
  });

  it("opens General only, groups rows under each provider and links to the sections", async () => {
    vi.stubGlobal("fetch", vi.fn(async (url: string) => new Response(JSON.stringify(url === "/api/config" ? { default_role: "ask", providers: { claude: { quota_ceiling_pct: 90 } } } : []))));
    window.location.hash = "#/settings";
    render(<App />);
    const heading = await screen.findByRole("heading", { level: 3, name: "claude" });
    expect(heading.closest("details")).not.toHaveAttribute("open");
    const links = screen.getByRole("navigation", { name: "Settings sections" });
    await userEvent.setup().click(within(links).getByRole("button", { name: "Providers" }));
    expect(heading.closest("details")).toHaveAttribute("open");
    expect(within(links).getByRole("button", { name: "Roles" })).toBeInTheDocument();
    expect(screen.getByLabelText("claude · quota ceiling pct")).toBeInTheDocument();
  });

  it("folds the run map legend on a phone and keeps the zoom buttons off the cards", () => {
    Object.defineProperty(window, "innerWidth", { value: 390, configurable: true });
    window.location.hash = "#/pipeline";
    render(<App />);
    expect(screen.getByText("Legend").closest("details")).not.toHaveAttribute("open");
    expect(screen.getByRole("application").querySelector(".zoomctl")).toBeNull();
    expect(screen.getByRole("group", { name: "Zoom" })).toBeInTheDocument();
  });
});
