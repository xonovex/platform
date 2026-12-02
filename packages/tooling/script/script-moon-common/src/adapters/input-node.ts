import {readFileSync} from "node:fs";
import type {Input} from "../input.js";

/** Reads the standard input of the current process to its end. */
export const processInput: Input = {
  readAll: () => readFileSync(0, "utf8"),
};
