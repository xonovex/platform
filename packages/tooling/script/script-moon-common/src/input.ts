/**
 * The text a script reads on its standard input. adapters/input-node.ts reads
 * the process stream, and adapters/input-memory.ts gives a unit spec its text.
 */
export interface Input {
  /** Returns all of the input as UTF-8 text. */
  readonly readAll: () => string;
}
