import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {memoryInput} from "@xonovex/script-moon-common/adapters/input-memory";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import {describe, expect, it} from "vitest";
import {canonicalText} from "../../../src/manifest.js";
import {main} from "../../../src/mirror-manifest.js";

const commit = "b".repeat(40);
const hash = "3".repeat(64);
const path = "/pkg/mirror.json";
const text = canonicalText({
  source: {repository: "drodan/drodan-platform", commit},
  files: {"a.txt": {source: "src/a.txt", sha256: hash}},
});
const rows = `a.txt\tsrc/a.txt\t${hash}\n`;

// A file system whose replaceFile records each path and can be made to fail.
const fileSystem = (
  files: Record<string, string>,
  failWrite = false,
): FileSystem & {writes: string[]} => {
  const fs = memoryFileSystem({files, directories: ["/pkg"]});
  const writes: string[] = [];
  return {
    ...fs,
    writes,
    replaceFile: (file, content) => {
      if (failWrite) throw new Error("disk full");
      writes.push(file);
      fs.replaceFile(file, content);
    },
  };
};

const run = (argv: readonly string[], fs: FileSystem, input = "") => {
  const output = memoryOutput();
  const code = main(argv, {fs, input: memoryInput(input), output});
  return {code, stdout: output.stdoutLines(), stderr: output.stderrLines()};
};

describe("moon-mirror-manifest", () => {
  it("checks a manifest and prints its rows", () => {
    expect(run(["check", path], fileSystem({[path]: text}))).toEqual({
      code: 0,
      stdout: [commit, `a.txt\tsrc/a.txt\t${hash}`],
      stderr: [],
    });
  });

  it("lists a manifest", () => {
    expect(run(["list", path], fileSystem({[path]: text}))).toEqual({
      code: 0,
      stdout: ["a.txt\tsrc/a.txt"],
      stderr: [],
    });
  });

  it("reports a manifest it cannot read", () => {
    expect(run(["list", path], fileSystem({}))).toEqual({
      code: 1,
      stdout: [],
      stderr: [`mirror.json: cannot read ${path}`],
    });
  });

  it("reports the problems of a manifest", () => {
    expect(run(["check", path], fileSystem({[path]: "[]"}))).toEqual({
      code: 1,
      stdout: [],
      stderr: ["mirror.json: is not a JSON object"],
    });
  });

  it("writes the manifest of the rows on stdin", () => {
    const fs = fileSystem({});
    expect(run(["write", path, commit], fs, rows).code).toBe(0);
    expect(fs.readText(path)).toBe(text);
  });

  it("leaves a manifest with the same text untouched", () => {
    const fs = fileSystem({[path]: text});
    expect(run(["write", path, commit], fs, rows).code).toBe(0);
    expect(fs.writes).toEqual([]);
  });

  it("replaces a manifest of the same length with other text", () => {
    const other = text.replace(hash, "4".repeat(64));
    const fs = fileSystem({[path]: other});
    expect(run(["write", path, commit], fs, rows).code).toBe(0);
    expect(fs.writes).toEqual([path]);
  });

  it("reports rows it cannot write and writes nothing", () => {
    const fs = fileSystem({});
    expect(run(["write", path, commit], fs, "a.txt\n")).toEqual({
      code: 1,
      stdout: [],
      stderr: ["mirror.json: row 1 has 1 tab-separated fields, expected 3"],
    });
    expect(fs.writes).toEqual([]);
  });

  it("reports a manifest it cannot replace", () => {
    expect(
      run(["write", path, commit], fileSystem({}, true), rows).stderr,
    ).toEqual([`mirror.json: cannot write ${path}`]);
  });

  it.each([
    [[]],
    [["check"]],
    [["check", path, commit]],
    [["list", path, commit]],
    [["write", path]],
    [["write", path, commit, "extra"]],
    [["remove", path]],
  ])("prints the usage and exits 2 for %j", (argv) => {
    expect(run(argv, fileSystem({}))).toEqual({
      code: 2,
      stdout: [],
      stderr: [
        "usage: moon-mirror-manifest check <manifest> | list <manifest> | write <manifest> <commit>",
      ],
    });
  });
});
