import {describe, expect, it} from "vitest";
import {
  canonicalText,
  checkManifest,
  decodeManifest,
  listManifest,
  manifestText,
} from "../../../src/manifest.js";

const commit = "a".repeat(40);
const hashA = "1".repeat(64);
const hashB = "2".repeat(64);

const manifest = {
  source: {repository: "drodan/drodan-platform", commit},
  files: {
    "b.txt": {source: "src/b.txt", sha256: hashB},
    "a.txt": {source: "src/a.txt", sha256: hashA},
  },
};

const decoded = (value: unknown, raw?: string) => ({
  raw:
    raw ??
    (typeof value === "object" && value !== null && !Array.isArray(value)
      ? canonicalText(value as Record<string, unknown>)
      : JSON.stringify(value)),
  value,
});

const problemsOf = (result: {problems?: readonly string[]}) =>
  result.problems ?? [];

describe("canonicalText", () => {
  it("orders the known keys first and the rest by name, with a final newline", () => {
    expect(
      canonicalText({
        z: 1,
        files: {b: {sha256: "h", x: 1, source: "s"}, a: "kept"},
        source: {commit: "c", extra: 1, repository: "r"},
      }),
    ).toBe(
      `${JSON.stringify(
        {
          source: {repository: "r", commit: "c", extra: 1},
          files: {a: "kept", b: {source: "s", sha256: "h", x: 1}},
          z: 1,
        },
        null,
        2,
      )}\n`,
    );
  });

  it("keeps a source or files value that is not an object", () => {
    expect(canonicalText({source: 1, files: []})).toBe(
      `${JSON.stringify({source: 1, files: []}, null, 2)}\n`,
    );
  });
});

const encode = (text: string) => new TextEncoder().encode(text);

describe("decodeManifest", () => {
  it("reports a file that could not be read", () => {
    expect(decodeManifest(undefined, "p/mirror.json")).toEqual({
      problems: ["cannot read p/mirror.json"],
    });
  });

  it("reports bytes that are not UTF-8", () => {
    expect(decodeManifest(new Uint8Array([0xff]), "m")).toEqual({
      problems: ["is not valid UTF-8"],
    });
  });

  it("reports text that is not JSON", () => {
    expect(decodeManifest(encode("{"), "m")).toEqual({
      problems: ["is not valid JSON"],
    });
  });

  it("parses past a byte order mark and keeps it in the raw text", () => {
    expect(decodeManifest(encode("\uFEFF{}"), "m")).toEqual({
      value: {raw: "\uFEFF{}", value: {}},
    });
  });
});

describe("checkManifest", () => {
  it("returns the commit and the files in path order", () => {
    expect(checkManifest(decoded(manifest))).toEqual({
      value: [
        commit,
        `a.txt\tsrc/a.txt\t${hashA}`,
        `b.txt\tsrc/b.txt\t${hashB}`,
      ],
    });
  });

  it("reports text that is not in canonical form", () => {
    expect(
      problemsOf(checkManifest(decoded(manifest, JSON.stringify(manifest)))),
    ).toEqual([
      "is not in canonical form (sorted keys, 2-space indent, LF, final newline)",
    ]);
  });

  it("reports a value that is not an object", () => {
    expect(problemsOf(checkManifest(decoded([])))).toEqual([
      "is not a JSON object",
    ]);
  });

  it("reports missing and unknown top-level keys", () => {
    expect(problemsOf(checkManifest(decoded({extra: 1})))).toEqual([
      'unknown key "extra" at top level',
      "missing source",
      "missing files",
    ]);
  });

  it("reports each problem of the source", () => {
    expect(
      problemsOf(checkManifest(decoded({source: {extra: 1}, files: {}}))),
    ).toEqual([
      'unknown key "extra" in source',
      "missing source.repository",
      "missing source.commit",
    ]);
    expect(
      problemsOf(
        checkManifest(
          decoded({source: {repository: "x", commit: "ABC"}, files: {}}),
        ),
      ),
    ).toEqual([
      'source.repository must be "drodan/drodan-platform"',
      "source.commit is not 40 lowercase hex characters",
    ]);
    expect(problemsOf(checkManifest(decoded({source: 1, files: {}})))).toEqual([
      "source is not an object",
    ]);
  });

  it("reports files that are not an object", () => {
    expect(
      problemsOf(checkManifest(decoded({source: manifest.source, files: 1}))),
    ).toEqual(["files is not an object"]);
  });

  it("reports each problem of a file entry", () => {
    const files = {
      "moon.yml": {source: "a", sha256: hashA},
      "not-object": 1,
      "no-keys": {extra: 1},
      "bad-values": {source: 1, sha256: "ABC"},
      "bad-path": {source: "/abs", sha256: hashA},
    };
    expect(
      problemsOf(checkManifest(decoded({source: manifest.source, files}))),
    ).toEqual([
      'files["bad-path"].source is not a valid source path: must be relative',
      'files["bad-values"].source is not a string',
      'files["bad-values"].sha256 is not 64 lowercase hex characters',
      'files["moon.yml"] is not a valid mirror path: is a reserved project file name',
      'unknown key "extra" in files["no-keys"]',
      'missing files["no-keys"].source',
      'missing files["no-keys"].sha256',
      'files["not-object"] is not an object',
    ]);
  });

  it.each([
    ["", "is empty"],
    ["a/", "must not end with /"],
    ["a b", "contains a character outside A-Z a-z 0-9 . _ @ + / -"],
    ["a//b", "contains an empty segment"],
    ["a/../b", "contains a . or .. segment"],
  ])("reports the source path %j: %s", (path, problem) => {
    const files = {"a.txt": {source: path, sha256: hashA}};
    expect(
      problemsOf(checkManifest(decoded({source: manifest.source, files}))),
    ).toEqual([`files["a.txt"].source is not a valid source path: ${problem}`]);
  });
});

describe("listManifest", () => {
  it("lists the paths of a manifest without a commit or hashes", () => {
    expect(
      listManifest(
        decoded({
          source: {repository: "drodan/drodan-platform"},
          files: {"a.txt": {source: "src/a.txt"}, x: {source: "y", note: 1}},
        }),
      ),
    ).toEqual({value: ["a.txt\tsrc/a.txt", "x\ty"]});
  });

  it("reports the problems that a list cannot pass", () => {
    expect(
      problemsOf(listManifest(decoded({source: {}, files: {a: {}}}))),
    ).toEqual(["missing source.repository", 'missing files["a"].source']);
  });
});

describe("manifestText", () => {
  it("writes the canonical manifest of the rows", () => {
    expect(
      manifestText(
        commit,
        `b.txt\tsrc/b.txt\t${hashB}\na.txt\tsrc/a.txt\t${hashA}\n`,
      ),
    ).toEqual({value: canonicalText(manifest)});
  });

  it("writes a manifest without files for empty input", () => {
    expect(manifestText(commit, "")).toEqual({
      value: canonicalText({source: manifest.source, files: {}}),
    });
  });

  it("reports each problem of the commit and the rows", () => {
    expect(
      problemsOf(
        manifestText(
          "abc",
          [
            "a.txt\tsrc/a.txt",
            `mirror.json\t/abs\tABC`,
            `a.txt\tsrc/a.txt\t${hashA}`,
            `a.txt\tsrc/a.txt\t${hashA}`,
          ].join("\n"),
        ),
      ),
    ).toEqual([
      "source.commit is not 40 lowercase hex characters",
      "row 1 has 2 tab-separated fields, expected 3",
      'row 2 mirror path "mirror.json": is a reserved project file name',
      'row 2 source path "/abs": must be relative',
      "row 2 sha256 is not 64 lowercase hex characters",
      'row 4 duplicates mirror path "a.txt"',
    ]);
  });
});
