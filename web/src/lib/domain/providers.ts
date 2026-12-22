export const PROVIDER_GLYPHS: Record<string, string> = {
  claude: "◆",
  grok: "▲",
  gemini: "✦",
  codex: "■",
  agy: "▼",
};

export function providerGlyph(family: string): string {
  return PROVIDER_GLYPHS[family] ?? "◇";
}

export function familiesOf(families: string[]): string[] {
  return [...new Set(families)].filter((f) => f !== "").sort();
}
