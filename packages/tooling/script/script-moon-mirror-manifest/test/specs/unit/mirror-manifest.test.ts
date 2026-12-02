import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {describe, expect, it} from "vitest";
import {canonicalText} from "../../../src/manifest.js";
import {main, type ManifestStore} from "../../../src/mirror-manifest.js";

const commit = "b".repeat(40);
const hash = "3".repeat(64);
const path = "/pkg/mirror.json";
const text = canonicalText({
  source: {repository: "drodan/drodan-platform", commit},
  files: {"a.txt": {source: "src/a.txt", sha256: hash}},
});
const rows = `a.txt\tsrc/a.txt\t${hash}\n`;

const memoryStore = (
  files: Record<string, string>,
  failWrite = false,
): ManifestStore & {writes: string[]} => {
  const writes: string[] = [];
  return {
    writes,
    read: (file) =>
      file in files ? new TextEncoder().encode(files[file]) : undefined,
    replace: (file, content) => {
      if (failWrite) throw new Error("disk full");
      writes.push(file);
      files[file] = content;
    },
  };
};

const run = (argv: readonly string[], store: ManifestStore, input = "") => {
  const output = memoryOutput();
  const code = main(argv, {store, readInput: () => input, output});
  return {code, stdout: output.stdoutLines(), stderr: output.stderrLines()};
};

describe("moon-mirror-manifest", () => {
  it("checks a manifest and prints its rows", () => {
    expect(run(["check", path], memoryStore({[path]: text}))).toEqual({
      code: 0,
      stdout: [commit, `a.txt\tsrc/a.txt\t${hash}`],
      stderr: [],
    });
  });

  it("lists a manifest", () => {
    expect(run(["list", path], memoryStore({[path]: text}))).toEqual({
      code: 0,
      stdout: ["a.txt\tsrc/a.txt"],
      stderr: [],
    });
  });

  it("reports a manifest it cannot read", () => {
    expect(run(["list", path], memoryStore({}))).toEqual({
      code: 1,
      stdout: [],
      stderr: [`mirror.json: cannot read ${path}`],
    });
  });

  it("reports the problems of a manifest", () => {
    expect(run(["check", path], memoryStore({[path]: "[]"}))).toEqual({
      code: 1,
      stdout: [],
      stderr: ["mirror.json: is not a JSON object"],
    });
  });

  it("writes the manifest of the rows on stdin", () => {
    const files: Record<string, string> = {};
    const store = memoryStore(files);
    expect(run(["write", path, commit], store, rows).code).toBe(0);
    expect(files[path]).toBe(text);
  });

  it("leaves a manifest with the same text untouched", () => {
    const store = memoryStore({[path]: text});
    expect(run(["write", path, commit], store, rows).code).toBe(0);
    expect(store.writes).toEqual([]);
  });

  it("replaces a manifest of the same length with other text", () => {
    const other = text.replace(hash, "4".repeat(64));
    const store = memoryStore({[path]: other});
    expect(run(["write", path, commit], store, rows).code).toBe(0);
    expect(store.writes).toEqual([path]);
  });

  it("reports rows it cannot write and writes nothing", () => {
    const store = memoryStore({});
    expect(run(["write", path, commit], store, "a.txt\n")).toEqual({
      code: 1,
      stdout: [],
      stderr: ["mirror.json: row 1 has 1 tab-separated fields, expected 3"],
    });
    expect(store.writes).toEqual([]);
  });

  it("reports a manifest it cannot replace", () => {
    expect(
      run(["write", path, commit], memoryStore({}, true), rows).stderr,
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
    expect(run(argv, memoryStore({}))).toEqual({
      code: 2,
      stdout: [],
      stderr: [
        "usage: moon-mirror-manifest check <manifest> | list <manifest> | write <manifest> <commit>",
      ],
    });
  });
});
