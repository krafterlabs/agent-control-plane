export function stripLegacyToken(): void {
  const url = new URL(window.location.href);
  if (!url.searchParams.has("t")) return;
  url.searchParams.delete("t");
  history.replaceState(null, "", url.pathname + url.search + url.hash);
}
