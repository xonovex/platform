import {describe, expect, it} from "vitest";
import {
  manifestIdentity,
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
