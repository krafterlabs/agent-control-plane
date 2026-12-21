import { API_TIMEOUT_MS } from "./constants";
import { ApiForbiddenError, ApiParseError, ApiUnavailableError } from "./errors";

export type ApiGetOptions = {
  method?: "GET" | "POST";
  fetchImpl?: typeof fetch;
  signal?: AbortSignal;
  timeoutMs?: number;
};

export async function apiGet(path: string, options: ApiGetOptions = {}): Promise<unknown> {
  const fetchImpl = options.fetchImpl ?? fetch;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), options.timeoutMs ?? API_TIMEOUT_MS);
  const signal = options.signal ?? controller.signal;
  try {
    const response = await fetchImpl(path, {
      method: options.method ?? "GET",
      headers: { Accept: "application/json" },
      signal,
    });
    if (response.status === 401 || response.status === 403) {
      throw new ApiForbiddenError();
    }
    if (!response.ok) {
      throw new ApiUnavailableError(await serverError(response));
    }
    try {
      return await response.json();
    } catch {
      throw new ApiParseError();
    }
  } finally {
    clearTimeout(timeout);
  }
}
async function serverError(response: Response): Promise<string | undefined> {
  try {
    const body: unknown = await response.json();
    if (typeof body === "object" && body !== null && typeof (body as { error?: unknown }).error === "string") {
      return (body as { error: string }).error;
    }
  } catch {
    return undefined;
  }
  return undefined;
}
