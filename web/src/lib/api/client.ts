import { API_HEADER_TOKEN, API_TIMEOUT_MS } from "./constants";
import { ApiParseError, ApiTokenRejectedError, ApiUnavailableError } from "./errors";

export type ApiGetOptions = {
  token: string;
  fetchImpl?: typeof fetch;
  signal?: AbortSignal;
};

export async function apiGet(path: string, options: ApiGetOptions): Promise<unknown> {
  const fetchImpl = options.fetchImpl ?? fetch;
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), API_TIMEOUT_MS);
  const signal = options.signal ?? controller.signal;
  try {
    const response = await fetchImpl(path, {
      headers: {
        Accept: "application/json",
        [API_HEADER_TOKEN]: options.token,
      },
      signal,
    });
    if (response.status === 401 || response.status === 403) {
      throw new ApiTokenRejectedError();
    }
    if (response.status >= 500) {
      throw new ApiUnavailableError();
    }
    if (!response.ok) {
      throw new ApiUnavailableError();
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