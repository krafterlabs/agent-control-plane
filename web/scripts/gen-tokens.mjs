import { readFileSync, writeFileSync } from "node:fs";
import { buildTokensCss } from "../src/tokens/build-css.ts";

const here = new URL("../src/tokens/", import.meta.url);
const tokens = JSON.parse(readFileSync(new URL("tokens.json", here), "utf8"));
writeFileSync(new URL("tokens.css", here), buildTokensCss(tokens));
