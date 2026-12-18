import { afterEach, describe, expect, it } from "vitest";
import { clearTokenForTests, readToken } from "./token";

describe("readToken", () => {
  afterEach(() => {
    clearTokenForTests();
    history.replaceState(null, "", "/");
  });

  it("strips t from the URL and keeps the token in memory only", () => {
    history.replaceState(null, "", "/?t=secret-token#agents");
    const first = readToken();
    expect(first).toBe("secret-token");
    expect(window.location.search).toBe("");
    expect(window.location.pathname).toBe("/");
    expect(window.location.hash).toBe("#agents");
    const second = readToken();
    expect(second).toBe("secret-token");
  });
});