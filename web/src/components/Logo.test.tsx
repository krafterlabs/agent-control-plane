import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Logo } from "@/components/Logo";

describe("Logo", () => {
  it("is an accessible image named ACP", () => {
    render(<Logo />);
    expect(screen.getByRole("img", { name: "ACP" })).toBeTruthy();
  });

  it("sizes in rem and follows the accent token", () => {
    render(<Logo size={2} />);
    const el = screen.getByRole("img", { name: "ACP" });
    expect(el.getAttribute("style")).toContain("2rem");
    expect(el.getAttribute("style")).toContain("var(--color-accent-base)");
  });
});
