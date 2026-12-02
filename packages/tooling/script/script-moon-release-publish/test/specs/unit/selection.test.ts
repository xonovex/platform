import {describe, expect, it} from "vitest";
import {
  manifestIdentity,
  parseReleaseProjects,
  parseTaskProjectIds,
  selectReleaseTargets,
} from "../../../src/selection.js";

const projects = [
  {id: "cli", source: "packages/cli", tags: ["cli"]},
  {id: "cli-github", source: "packages/cli-github", tags: ["github-release"]},
  {id: "other", source: "packages/other", tags: ["npm"]},
];

describe("selectReleaseTargets", () => {
  it("selects the projects in name order with the packages they release", () => {
    expect(
      selectReleaseTargets(
        "ci-publish-dry-run",
        "base",
        ["cli-github", "cli"],
        projects,
      ),
    ).toEqual([
      {target: "cli:ci-publish-dry-run", packageRoot: "packages/cli"},
      {target: "cli-github:ci-publish-dry-run", packageRoot: "packages/cli"},
    ]);
  });

  it("fails on an empty selection and names its base", () => {
    expect(() =>
      selectReleaseTargets("ci-publish-dry-run", "HEAD~1", [], projects),
    ).toThrow(/No ci-publish-dry-run targets changed since HEAD~1/);
  });

  it("fails on a project the project list does not hold", () => {
    expect(() =>
      selectReleaseTargets("ci-publish", "base", ["ghost"], projects),
    ).toThrow("Unknown release project ghost");
  });
});

describe("parseTaskProjectIds", () => {
  it("returns the project IDs of the task query", () => {
    expect(
      parseTaskProjectIds(
        JSON.stringify({tasks: {cli: {"ci-publish": {}}}, options: {}}),
      ),
    ).toEqual(["cli"]);
  });

  it("fails on malformed JSON", () => {
    expect(() => parseTaskProjectIds("{")).toThrow(
      "invalid Moon task query output: malformed JSON",
    );
  });

  it("fails on output without tasks", () => {
    expect(() => parseTaskProjectIds("{}")).toThrow(
      /^invalid Moon task query output: .*tasks/s,
    );
  });
});

describe("parseReleaseProjects", () => {
  it("returns each project with its tags, and none when it has no tags", () => {
    expect(
      parseReleaseProjects(
        JSON.stringify({
          projects: [
            {id: "a", source: "packages/a", config: {tags: ["npm"]}, extra: 1},
            {id: "b", source: "packages/b", config: {}},
          ],
        }),
      ),
    ).toEqual([
      {id: "a", source: "packages/a", tags: ["npm"]},
      {id: "b", source: "packages/b", tags: []},
    ]);
  });

  it("fails on a project without a source", () => {
    expect(() =>
      parseReleaseProjects(JSON.stringify({projects: [{id: "a", config: {}}]})),
    ).toThrow(/^invalid Moon project query output: .*source/s);
  });
});

describe("manifestIdentity", () => {
  it("returns the name and the version", () => {
    expect(
      manifestIdentity(
        JSON.stringify({name: "@x/cli", version: "1.2.3"}),
        "packages/cli/package.json",
      ),
    ).toBe("@x/cli@1.2.3");
  });

  it("fails on a manifest without a version", () => {
    expect(() =>
      manifestIdentity(JSON.stringify({name: "@x/cli"}), "p/package.json"),
    ).toThrow("p/package.json must declare a name and a version");
  });

  it("fails on a manifest that is not JSON", () => {
    expect(() => manifestIdentity("{", "p/package.json")).toThrow(
      "invalid p/package.json: malformed JSON",
    );
  });
});
