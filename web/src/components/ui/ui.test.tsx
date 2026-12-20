import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Button } from "./Button";
import { StatePanel } from "./StatePanel";

describe("ui components", () => {
  it("StatePanel is an alert only for errors and shows title and detail", () => {
    const { rerender } = render(<StatePanel title="Nothing here" detail="Start a run." />);
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.getByRole("heading", { name: "Nothing here" })).toBeInTheDocument();
    rerender(<StatePanel title="ACP is not answering." detail="acp: ledger is locked" tone="error" />);
    expect(screen.getByRole("alert")).toHaveTextContent("acp: ledger is locked");
  });

  it("Button is disabled and marked busy while busy", () => {
    render(<Button busy variant="primary">Go</Button>);
    const b = screen.getByRole("button", { name: "Go" });
    expect(b).toBeDisabled();
    expect(b).toHaveAttribute("aria-busy", "true");
    expect(b.className).toBe("btn primary");
  });
});
