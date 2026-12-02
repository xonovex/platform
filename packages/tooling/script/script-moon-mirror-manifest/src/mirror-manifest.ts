import type {Output} from "@xonovex/script-moon-common/output";
import {
  checkManifest,
  decodeManifest,
  listManifest,
  manifestText,
  type Checked,
} from "./manifest.js";

/** Where a manifest is read from and written to. */
export interface ManifestStore {
  /** The bytes of the file, or undefined when it cannot be read. */
  readonly read: (path: string) => Uint8Array | undefined;
  /** Replaces the file in one step, so a reader never sees half of it. */
  readonly replace: (path: string, text: string) => void;
}

export interface MirrorManifestDependencies {
  readonly store: ManifestStore;
  /** The rows to write, one `mirror<TAB>source<TAB>sha256` line each. */
  readonly readInput: () => string;
  readonly output: Output;
}

const USAGE =
  "usage: moon-mirror-manifest check <manifest> | list <manifest> | write <manifest> <commit>";

const report = (output: Output, problems: readonly string[]): number => {
  for (const problem of problems) output.stderr(`mirror.json: ${problem}`);
  return 1;
};

const print = (output: Output, result: Checked<readonly string[]>): number => {
  if (result.problems !== undefined) return report(output, result.problems);
  for (const line of result.value) output.stdout(line);
  return 0;
};

const read = (
  dependencies: MirrorManifestDependencies,
  path: string,
  use: (decoded: {raw: string; value: unknown}) => Checked<readonly string[]>,
): number => {
  const decoded = decodeManifest(dependencies.store.read(path), path);
  if (decoded.problems !== undefined) {
    return report(dependencies.output, decoded.problems);
  }
  return print(dependencies.output, use(decoded.value));
};

const sameBytes = (left: Uint8Array | undefined, right: Uint8Array): boolean =>
  left?.length === right.length &&
  left.every((byte, index) => byte === right[index]);

// A manifest that already holds the text stays untouched, so its timestamp
// does not change and a sync without news leaves the tree as it was.
const write = (
  dependencies: MirrorManifestDependencies,
  path: string,
  commit: string,
): number => {
  const {store, output} = dependencies;
  const result = manifestText(commit, dependencies.readInput());
  if (result.problems !== undefined) return report(output, result.problems);
  if (sameBytes(store.read(path), new TextEncoder().encode(result.value))) {
    return 0;
  }
  try {
    store.replace(path, result.value);
  } catch {
    return report(output, [`cannot write ${path}`]);
  }
  return 0;
};

/**
 * Checks, lists or writes the mirror.json of a mirror package for the mirror
 * shell scripts: exit 0 with the result on stdout, 1 with one
 * `mirror.json: <problem>` line per problem on stderr, or 2 on a usage error.
 */
export const main = (
  argv: readonly string[],
  dependencies: MirrorManifestDependencies,
): number => {
  const [command, path, commit, ...rest] = argv;
  if (path !== undefined && rest.length === 0) {
    if (command === "check" && commit === undefined) {
      return read(dependencies, path, checkManifest);
    }
    if (command === "list" && commit === undefined) {
      return read(dependencies, path, listManifest);
    }
    if (command === "write" && commit !== undefined) {
      return write(dependencies, path, commit);
    }
  }
  dependencies.output.stderr(USAGE);
  return 2;
};
