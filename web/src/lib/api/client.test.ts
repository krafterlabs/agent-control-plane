import { describe, expect, it } from "vitest";
import { apiGet } from "./client";
import { ApiForbiddenError, ApiUnavailableError } from "./errors";

describe("apiGet", () => {
  it("maps 403 to forbidden", async () => {
    const fetchImpl = async () => new Response("", { status: 403 });
    await expect(apiGet("/api/state", { fetchImpl: fetchImpl as typeof fetch })).rejects.toBeInstanceOf(
      ApiForbiddenError,
    );
  });

  it("maps 503 to unavailable", async () => {
    const fetchImpl = async () => new Response("", { status: 503 });
    await expect(apiGet("/api/state", { fetchImpl: fetchImpl as typeof fetch })).rejects.toBeInstanceOf(
      ApiUnavailableError,
    );
  });
});