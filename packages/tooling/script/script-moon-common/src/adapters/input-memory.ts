import type {Input} from "../input.js";

/** An Input that holds the text a case gives it. */
export const memoryInput = (text: string): Input => ({readAll: () => text});
