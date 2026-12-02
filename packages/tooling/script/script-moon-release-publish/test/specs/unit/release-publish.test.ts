import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import type {MoonAffectedQuery} from "@xonovex/script-moon-common/moon-query";
import type {MoonRunRequest} from "@xonovex/script-moon-common/moon-run";
import {describe, expect, it} from "vitest";
import {main} from "../../../src/release-publish.js";

const projects = [
  {id: "cli", source: "packages/cli", tags: ["npm"]},
  {id: "cli-github", source: "packages/cli-github", tags: ["github-release"]},
];

const setup = (affected: readonly string[]) => {
  const fs = memoryFileSystem({
    files: {
      "/repo/packages/cli/package.json": JSON.stringify({
        name: "@x/cli",
        version: "1.2.3",
      }),
    },
    directories: ["/repo/.moon"],
  });
  const output = memoryOutput();
  const calls: string[] = [];
  return {
    fs,
    output,
    calls,
    dependencies: {
      fs,
      output,
      listAffectedProjects: (rootDir: string, query: MoonAffectedQuery) => {
        calls.push(
          `affected ${rootDir} ${query.task} ${query.base}..${query.head}`,
        );
        return affected;
      },
      listProjects: (rootDir: string) => {
        calls.push(`projects ${rootDir}`);
        return projects;
      },
      runTargets: (rootDir: string, request: MoonRunRequest) => {
        calls.push(`run ${rootDir} ${JSON.stringify(request)}`);
      },
    },
  };
};

describe("moon-release-publish", () => {
  it("publishes the affected projects and lists what each releases", () => {
    const {output, calls, dependencies} = setup(["cli-github", "cli"]);

    const code = main(["--base", "abc"], "/repo/packages", dependencies);

    expect(code).toBe(0);
    expect(calls).toEqual([
      "affected /repo ci-publish abc..HEAD",
      "projects /repo",
      `run /repo ${JSON.stringify({targets: ["cli:ci-publish", "cli-github:ci-publish"], affected: {base: "abc", head: "HEAD"}, concurrency: 1, color: true})}`,
    ]);
    expect(output.stdoutLines()).toEqual([
      "Release targets changed since abc:",
      "  cli:ci-publish (@x/cli@1.2.3)",
      "  cli-github:ci-publish (@x/cli@1.2.3)",
    ]);
  });

  it("runs the dry-run task on the projects whose publish is affected", () => {
    const {calls, dependencies} = setup(["cli"]);

    main(["--base", "abc", "--dry-run"], "/repo", dependencies);

    expect(calls).toEqual([
      "affected /repo ci-publish abc..HEAD",
      "projects /repo",
      `run /repo ${JSON.stringify({targets: ["cli:ci-publish-dry-run"], affected: {base: "abc", head: "HEAD"}, concurrency: 1, color: true})}`,
    ]);
  });

  it("fails without a base and queries nothing", () => {
    const {calls, dependencies} = setup(["cli"]);

    expect(() => main(["--dry-run"], "/repo", dependencies)).toThrow(
      "moon-release-publish needs --base <commit>",
    );
    expect(calls).toEqual([]);
  });

  it("runs nothing when no project is affected", () => {
    const {calls, dependencies} = setup([]);

    expect(() => main(["--base", "abc"], "/repo", dependencies)).toThrow(
      /No ci-publish targets changed since abc/,
    );
    expect(calls.some((call) => call.startsWith("run"))).toBe(false);
  });

  it("prints the help and queries nothing", () => {
    const {output, calls, dependencies} = setup(["cli"]);

    expect(main(["--help"], "/repo", dependencies)).toBe(0);
    expect(output.stdoutLines()[0]).toMatch(/^Usage: moon-release-publish/);
    expect(calls).toEqual([]);
  });
});
