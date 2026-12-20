export const PROVIDER_GLYPHS: Record<string, string> = {
  claude: "◆",
  grok: "▲",
  gemini: "✦",
  codex: "■",
};

const SPARE_GLYPHS = ["◇", "▼", "◈", "□"];

export function providerGlyph(family: string, known: string[] = []): string {
  const fixed = PROVIDER_GLYPHS[family];
  if (fixed) return fixed;
  const extras = [...new Set(known)].filter((f) => !(f in PROVIDER_GLYPHS)).sort();
  const index = Math.max(0, extras.indexOf(family));
  return SPARE_GLYPHS[index % SPARE_GLYPHS.length] ?? "◇";
}
