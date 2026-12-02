import {describe, expect, it} from "vitest";
import {memoryFileSystem} from "../../../src/adapters/file-system-memory.js";
import {
  packageJsonPaths,
  parseMoonProjects,
  parseMoonTaskProjectIds,
} from "../../../src/moon-query.js";

describe("parseMoonProjects", () => {
  it("returns each project with its tags and drops the other Moon fields", () => {
    const projects = parseMoonProjects(
      JSON.stringify({
        projects: [
          {
            id: "example",
            source: "packages/example",
            aliases: [{alias: "@xonovex/example", plugin: "javascript"}],
            config: {tags: ["npm"], language: "typescript"},
          },
          {id: "bare", source: "packages/bare", config: {}},
          {id: "unconfigured", source: "packages/unconfigured"},
        ],
      }),
    );

    expect(projects).toEqual([
      {id: "example", source: "packages/example", tags: ["npm"]},
      {id: "bare", source: "packages/bare", tags: []},
      {id: "unconfigured", source: "packages/unconfigured", tags: []},
    ]);
  });

  it("rejects project entries without a source", () => {
    expect(() =>
      parseMoonProjects(JSON.stringify({projects: [{id: "example"}]})),
    ).toThrow("invalid Moon project query output");
  });

  it("reports malformed JSON from a Moon query", () => {
    expect(() => parseMoonProjects("{")).toThrow(
      "invalid Moon project query output: malformed JSON",
    );
  });
});

describe("parseMoonTaskProjectIds", () => {
  it("returns the project IDs of a task query in name order", () => {
    expect(
      parseMoonTaskProjectIds(
        JSON.stringify({tasks: {b: {"ci-publish": {}}, a: {}}, options: {}}),
      ),
    ).toEqual(["a", "b"]);
  });

  it("rejects output without tasks", () => {
    expect(() => parseMoonTaskProjectIds("{}")).toThrow(
      /^invalid Moon task query output: .*tasks/s,
    );
  });

  it("reports malformed JSON from a Moon query", () => {
    expect(() => parseMoonTaskProjectIds("{")).toThrow(
      "invalid Moon task query output: malformed JSON",
    );
  });
});

describe("packageJsonPaths", () => {
  it("lists the manifest of every project that holds one", () => {
    const fs = memoryFileSystem({
      files: {"/repo/packages/with/package.json": "{}"},
      directories: ["/repo/packages/without"],
    });

    expect(
      packageJsonPaths(
        "/repo",
        [
          {id: "with", source: "packages/with", tags: []},
          {id: "without", source: "packages/without", tags: []},
        ],
        fs,
      ),
    ).toEqual(["/repo/packages/with/package.json"]);
  });
});
