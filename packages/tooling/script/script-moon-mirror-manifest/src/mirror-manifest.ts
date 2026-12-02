import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import type {Input} from "@xonovex/script-moon-common/input";
import type {Output} from "@xonovex/script-moon-common/output";
import {
  checkManifest,
  decodeManifest,
  listManifest,
  manifestText,
  type Checked,
} from "./manifest.js";

export interface MirrorManifestDependencies {
  readonly fs: FileSystem;
  /** The rows that write reads, one `mirror<TAB>source<TAB>sha256` line each. */
  readonly input: Input;
  readonly output: Output;
}

const USAGE =
  "usage: moon-mirror-manifest check <manifest> | list <manifest> | write <manifest> <commit>";

// The bytes of the file, or undefined when it cannot be read, which the
// caller reports as a problem of the manifest.
const readBytes = (fs: FileSystem, path: string): Uint8Array | undefined => {
  try {
    return fs.readBytes(path);
  } catch {
    return undefined;
  }
};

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
  const decoded = decodeManifest(readBytes(dependencies.fs, path), path);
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
  const {fs, output} = dependencies;
  const result = manifestText(commit, dependencies.input.readAll());
  if (result.problems !== undefined) return report(output, result.problems);
  if (sameBytes(readBytes(fs, path), new TextEncoder().encode(result.value))) {
    return 0;
  }
  try {
    fs.replaceFile(path, result.value);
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
