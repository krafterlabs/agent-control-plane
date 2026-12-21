import { describe, expect, it } from "vitest";
import { proxiedOrigin } from "./dev-proxy";

describe("proxiedOrigin", () => {
  const target = "http://127.0.0.1:6900/?t=old";

  it("maps the dev page's own origin to the dashboard origin", () => {
    expect(proxiedOrigin("http://localhost:5173", "localhost:5173", target)).toBe("http://127.0.0.1:6900");
  });

  it("leaves foreign, null and missing origins for the server to refuse", () => {
    expect(proxiedOrigin("http://evil.example", "localhost:5173", target)).toBeUndefined();
    expect(proxiedOrigin("null", "localhost:5173", target)).toBeUndefined();
    expect(proxiedOrigin(undefined, "localhost:5173", target)).toBeUndefined();
  });
});
