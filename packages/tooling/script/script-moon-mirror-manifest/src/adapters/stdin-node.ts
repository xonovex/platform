import {readFileSync} from "node:fs";

/** Reads all of the standard input of the current process as UTF-8. */
export const readStandardInput = (): string => readFileSync(0, "utf8");
