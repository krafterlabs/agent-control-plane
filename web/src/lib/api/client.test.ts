import { describe, expect, it } from "vitest";
import { API_HEADER_TOKEN } from "./constants";
import { apiGet } from "./client";
import { ApiTokenRejectedError, ApiUnavailableError } from "./errors";

describe("apiGet", () => {
  it("sends the token header", async () => {
    let seen: Headers | undefined;
    const fetchImpl: typeof fetch = async (_url, init) => {
      seen = new Headers(init?.headers);
      return new Response(JSON.stringify({ ok: true }), { status: 200 });
    };
    await apiGet("/api/state", { token: "tok", fetchImpl });
    expect(seen?.get(API_HEADER_TOKEN)).toBe("tok");
  });

  it("maps 403 to token rejected", async () => {
    const fetchImpl = async () => new Response("", { status: 403 });
    await expect(apiGet("/api/state", { token: "t", fetchImpl: fetchImpl as typeof fetch })).rejects.toBeInstanceOf(
      ApiTokenRejectedError,
    );
  });

  it("maps 503 to unavailable", async () => {
    const fetchImpl = async () => new Response("", { status: 503 });
    await expect(apiGet("/api/state", { token: "t", fetchImpl: fetchImpl as typeof fetch })).rejects.toBeInstanceOf(
      ApiUnavailableError,
    );
  });
});