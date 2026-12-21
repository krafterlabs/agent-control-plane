import { describe, expect, it } from "vitest";
import { stripLegacyToken } from "./legacy-link";

describe("stripLegacyToken", () => {
  it("drops t from an old link and keeps the path, other query values and hash", () => {
    history.replaceState(null, "", "/?t=secret&x=1#agents");
    stripLegacyToken();
    expect(window.location.pathname + window.location.search + window.location.hash).toBe("/?x=1#agents");
    history.replaceState(null, "", "/?t=secret#agents");
    stripLegacyToken();
    expect(window.location.search).toBe("");
    expect(window.location.hash).toBe("#agents");
  });
});
