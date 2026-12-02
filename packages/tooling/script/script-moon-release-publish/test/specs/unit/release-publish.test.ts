import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {describe, expect, it} from "vitest";
import {main} from "../../../src/release-publish.js";

const projectsText = JSON.stringify({
  projects: [
    {id: "cli", source: "packages/cli", config: {tags: ["npm"]}},
    {
      id: "cli-github",
      source: "packages/cli-github",
      config: {tags: ["github-release"]},
    },
  ],
});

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
      queryAffectedTasks: (rootDir: string, task: string, base: string) => {
        calls.push(`query tasks ${rootDir} ${task} ${base}`);
        return JSON.stringify({
          tasks: Object.fromEntries(affected.map((id) => [id, {}])),
        });
      },
      queryProjects: (rootDir: string) => {
        calls.push(`query projects ${rootDir}`);
        return projectsText;
      },
      runTargets: (
        rootDir: string,
        base: string,
        targets: readonly string[],
      ) => {
        calls.push(`run ${rootDir} ${base} ${targets.join(" ")}`);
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
      "query tasks /repo ci-publish abc",
      "query projects /repo",
      "run /repo abc cli:ci-publish cli-github:ci-publish",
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
      "query tasks /repo ci-publish abc",
      "query projects /repo",
      "run /repo abc cli:ci-publish-dry-run",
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
