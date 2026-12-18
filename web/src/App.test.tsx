import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import App from "./App";

describe("App", () => {
  it("shows dashboard title and a button", () => {
    render(<App />);
    expect(screen.getByText("ACP dashboard")).toBeInTheDocument();
    expect(screen.getByRole("button")).toBeInTheDocument();
  });
});