import path from "node:path";
import { fileURLToPath } from "node:url";

const DIR = path.dirname(fileURLToPath(import.meta.url));

export const TESTDATA = path.resolve(DIR, "../../../../testdata/web");