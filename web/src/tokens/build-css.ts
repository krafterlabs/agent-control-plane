type Leaf = { $value: unknown };
type Tree = { [key: string]: Tree | Leaf | string | undefined };

export type TokenFile = {
  color: { palette: Tree; light: Tree; dark: Tree };
  font: Tree;
  space: Tree;
  radius: Tree;
  shadow: Tree;
  motion: Tree;
  $extensions: Record<string, { contrastPairs?: [string, string, number][] }>;
};

const isLeaf = (node: unknown): node is Leaf =>
  typeof node === "object" && node !== null && "$value" in node;

function leaves(node: Tree, path: string[] = []): [string[], unknown][] {
  const out: [string[], unknown][] = [];
  for (const [key, child] of Object.entries(node)) {
    if (key.startsWith("$") || child === undefined || typeof child === "string") continue;
    if (isLeaf(child)) out.push([[...path, key], child.$value]);
    else out.push(...leaves(child as Tree, [...path, key]));
  }
  return out;
}

function lookup(file: TokenFile, ref: string): unknown {
  const parts = ref.slice(1, -1).split(".");
  let node: unknown = file;
  for (const part of parts) node = (node as Record<string, unknown>)[part];
  if (!isLeaf(node)) throw new Error(`token reference ${ref} does not resolve`);
  return node.$value;
}

export function resolve(file: TokenFile, value: unknown): unknown {
  let current = value;
  while (typeof current === "string" && /^\{.+\}$/.test(current)) current = lookup(file, current);
  return current;
}

const ROOT_PX = 16;

export function toRem(value: string): string {
  return value.replace(/(-?\d+(?:\.\d+)?)px\b/g, (_, n: string) => (Number(n) === 0 ? "0" : `${Number(n) / ROOT_PX}rem`));
}

function css(file: TokenFile, value: unknown): string {
  return toRem(raw(file, value));
}

function raw(file: TokenFile, value: unknown): string {
  const v = resolve(file, value);
  if (Array.isArray(v) && v.length === 4 && typeof v[0] === "number") return `cubic-bezier(${v.join(", ")})`;
  if (Array.isArray(v)) return v.map((f) => (/\s/.test(String(f)) ? `"${f}"` : String(f))).join(", ");
  if (typeof v === "object" && v !== null) {
    const s = v as Record<string, string>;
    return `${s.offsetX} ${s.offsetY} ${s.blur} ${s.spread} ${s.color}`;
  }
  return String(v);
}

function semantic(file: TokenFile, mode: "light" | "dark"): string[] {
  return leaves(file.color[mode]).map(
    ([path, value]) => `  --color-${path.join("-")}: ${css(file, value)};`,
  );
}

function shared(file: TokenFile): string[] {
  const lines: string[] = [];
  const groups: [keyof TokenFile, string][] = [
    ["font", "font"],
    ["space", "space"],
    ["radius", "radius"],
    ["shadow", "shadow"],
    ["motion", "motion"],
  ];
  for (const [group, prefix] of groups) {
    for (const [path, value] of leaves(file[group] as Tree)) {
      lines.push(`  --${prefix}-${path.join("-")}: ${css(file, value)};`);
    }
  }
  return lines;
}

export function buildTokensCss(file: TokenFile): string {
  const light = semantic(file, "light").join("\n");
  const dark = semantic(file, "dark").join("\n");
  return [
    "/* Generated from tokens.json by scripts/gen-tokens.mjs. Do not edit. */",
    ":root {",
    ...shared(file),
    "}",
    `:root[data-mode="light"] {\n  color-scheme: light;\n${light}\n}`,
    `:root[data-mode="dark"] {\n  color-scheme: dark;\n${dark}\n}`,
    `@media (prefers-color-scheme: light) {\n:root[data-mode="auto"] {\n  color-scheme: light;\n${light}\n}\n}`,
    `@media (prefers-color-scheme: dark) {\n:root[data-mode="auto"] {\n  color-scheme: dark;\n${dark}\n}\n}`,
    "",
  ].join("\n");
}

function channel(c: number): number {
  const s = c / 255;
  return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
}

function luminance(hex: string): number {
  const n = parseInt(hex.slice(1, 7), 16);
  return 0.2126 * channel((n >> 16) & 255) + 0.7152 * channel((n >> 8) & 255) + 0.0722 * channel(n & 255);
}

export function contrastRatio(a: string, b: string): number {
  const la = luminance(a);
  const lb = luminance(b);
  const hi = Math.max(la, lb);
  const lo = Math.min(la, lb);
  return (hi + 0.05) / (lo + 0.05);
}

export function semanticColor(file: TokenFile, mode: "light" | "dark", role: string): string {
  const node = role.split(".").reduce<unknown>((n, k) => (n as Record<string, unknown>)[k], file.color[mode]);
  if (!isLeaf(node)) throw new Error(`no ${mode} role ${role}`);
  return String(resolve(file, node.$value));
}

export function contrastPairs(file: TokenFile): [string, string, number][] {
  const ext = Object.values(file.$extensions).find((e) => e.contrastPairs);
  return ext?.contrastPairs ?? [];
}
