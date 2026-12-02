import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {afterEach, beforeEach, describe, expect, it} from "vitest";
import {nodeFileSystem} from "../../../../src/adapters/file-system-node.js";
import {
  queryMoonAffectedProjects,
  queryMoonProjects,
} from "../../../../src/adapters/moon-query-node.js";
import {runMoonTargets} from "../../../../src/adapters/moon-run-node.js";
import {findExecutable} from "../../../../src/executable.js";

// A fake npx on the search path answers the two queries and records each call
// with its directory and the commit in MOON_BASE.
describe("moon adapters", () => {
  let root: string;
  let resolveExecutable: (name: string) => string;

  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "moon-common-moon-"));
    const bin = join(root, "bin");
    mkdirSync(bin);
    const tasks = JSON.stringify({tasks: {b: {}, a: {}}});
    const projects = JSON.stringify({
      projects: [{id: "a", source: "packages/a", config: {tags: ["npm"]}}],
    });
    writeFileSync(
      join(bin, "npx"),
      [
        "#!/bin/sh",
        `echo "$PWD|\${MOON_BASE:-}|\${MOON_HEAD:-}|$*" >> "${join(root, "calls")}"`,
        `case "$2 $3" in`,
        `  "query tasks") echo '${tasks}' ;;`,
        `  "query projects") echo '${projects}' ;;`,
        "esac",
        "",
      ].join("\n"),
    );
    chmodSync(join(bin, "npx"), 0o755);
    resolveExecutable = (name) =>
      findExecutable(
        name,
        {searchPath: bin, extensions: undefined, platform: process.platform},
        nodeFileSystem,
      );
  });

  afterEach(() => {
    rmSync(root, {recursive: true, force: true});
  });

  const calls = (): readonly string[] =>
    readFileSync(join(root, "calls"), "utf8").trimEnd().split("\n");

  it("lists the projects with their tags", () => {
    expect(queryMoonProjects(resolveExecutable)(root)).toEqual([
      {id: "a", source: "packages/a", tags: ["npm"]},
    ]);
    expect(calls()).toEqual([`${root}|||moon query projects`]);
  });

  it("lists the projects whose task changed between two commits", () => {
    expect(
      queryMoonAffectedProjects(resolveExecutable)(root, {
        task: "ci-publish",
        base: "abc",
        head: "HEAD",
      }),
    ).toEqual(["a", "b"]);
    expect(calls()).toEqual([
      `${root}|abc|HEAD|moon query tasks --id ci-publish --affected=remote`,
    ]);
  });

  it("runs the targets in the workspace", () => {
    runMoonTargets(resolveExecutable)(root, {
      targets: ["a:build"],
      concurrency: 1,
    });

    expect(calls()).toEqual([`${root}|||moon run --concurrency 1 a:build`]);
  });
});
