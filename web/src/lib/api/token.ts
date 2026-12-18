let memoryToken = "";

export function readToken(): string {
  if (typeof window === "undefined") {
    return "";
  }
  const params = new URLSearchParams(window.location.search);
  const t = params.get("t") ?? "";
  if (t) {
    memoryToken = t;
    const next = window.location.pathname + window.location.hash;
    history.replaceState(null, "", next);
    return memoryToken;
  }
  if (memoryToken) {
    return memoryToken;
  }
  return "";
}

export function clearTokenForTests(): void {
  memoryToken = "";
}