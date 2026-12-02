import {
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {afterEach, beforeEach, describe, expect, it} from "vitest";
import {nodeManifestStore} from "../../../src/adapters/manifest-store-node.js";

describe("node manifest store", () => {
  let root: string;

  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "manifest-store-"));
  });

  afterEach(() => {
    rmSync(root, {recursive: true, force: true});
  });

  it("reads the bytes of a file and nothing for a missing one", () => {
    writeFileSync(join(root, "mirror.json"), "{}\n");
    const store = nodeManifestStore(42);

    expect(Buffer.from(store.read(join(root, "mirror.json")) ?? [])).toEqual(
      Buffer.from("{}\n"),
    );
    expect(store.read(join(root, "missing.json"))).toBeUndefined();
  });

  it("replaces a file and leaves no temporary file", () => {
    writeFileSync(join(root, "mirror.json"), "old\n");

    nodeManifestStore(42).replace(join(root, "mirror.json"), "new\n");

    expect(readFileSync(join(root, "mirror.json"), "utf8")).toBe("new\n");
    expect(readdirSync(root)).toEqual(["mirror.json"]);
  });

  it("fails in a missing directory and leaves no temporary file", () => {
    expect(() => {
      nodeManifestStore(42).replace(join(root, "no", "mirror.json"), "x");
    }).toThrow();
    expect(readdirSync(root)).toEqual([]);
  });
});
