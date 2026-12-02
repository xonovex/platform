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
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {
  queryMoonAffectedProjects,
  queryMoonProjects,
} from "@xonovex/script-moon-common/adapters/moon-query-node";
import {runMoonTargets} from "@xonovex/script-moon-common/adapters/moon-run-node";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {findExecutable} from "@xonovex/script-moon-common/executable";
import {afterEach, beforeEach, describe, expect, it} from "vitest";
import {main} from "../../../src/release-publish.js";

// Drives main through the real disk and moon adapters of script-moon-common, with a
// fake npx on the search path that answers the two queries and records each
// call with its directory and its affected range.
describe("release publish", () => {
  let root: string;
  let bin: string;

  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "release-publish-"));
    bin = join(root, "bin");
    mkdirSync(join(root, ".moon"));
    mkdirSync(join(root, "packages", "cli"), {recursive: true});
    mkdirSync(bin);
    writeFileSync(
      join(root, "packages", "cli", "package.json"),
      JSON.stringify({name: "@x/cli", version: "1.2.3"}),
    );
    const tasks = JSON.stringify({tasks: {cli: {}}});
    const projects = JSON.stringify({
      projects: [{id: "cli", source: "packages/cli", config: {tags: ["npm"]}}],
    });
    writeFileSync(
      join(bin, "npx"),
      [
        "#!/bin/sh",
        `echo "$PWD|\${MOON_BASE:-}|$*" >> "${join(root, "calls")}"`,
        `case "$2 $3" in`,
        `  "query tasks") echo '${tasks}' ;;`,
        `  "query projects") echo '${projects}' ;;`,
        "esac",
        "",
      ].join("\n"),
    );
    chmodSync(join(bin, "npx"), 0o755);
  });

  afterEach(() => {
    rmSync(root, {recursive: true, force: true});
  });

  it("selects through moon and runs the dry-run targets in the workspace", () => {
    const resolveExecutable = (name: string): string =>
      findExecutable(
        name,
        {searchPath: bin, extensions: undefined, platform: process.platform},
        nodeFileSystem,
      );
    const output = memoryOutput();

    const code = main(["--base", "abc", "--dry-run"], join(root, "packages"), {
      listAffectedProjects: queryMoonAffectedProjects(resolveExecutable),
      listProjects: queryMoonProjects(resolveExecutable),
      runTargets: runMoonTargets(resolveExecutable),
      fs: nodeFileSystem,
      output,
    });

    expect(code).toBe(0);
    expect(output.stdoutLines()).toEqual([
      "Release targets changed since abc:",
      "  cli:ci-publish-dry-run (@x/cli@1.2.3)",
    ]);
    expect(readFileSync(join(root, "calls"), "utf8").split("\n")).toEqual([
      `${root}|abc|moon query tasks --id ci-publish --affected=remote`,
      `${root}||moon query projects`,
      `${root}||moon run --color --concurrency 1 --base abc --head HEAD cli:ci-publish-dry-run`,
      "",
    ]);
  });
});
