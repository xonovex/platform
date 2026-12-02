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

// nodeFileSystem is the one FileSystem implementation the unit tier cannot drive,
// because it is the adapter onto a real disk. These cases pin its behaviour so the
// in-memory implementation the unit tier uses is answering the same questions.
describe("nodeFileSystem", () => {
  let root: string;

  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "moon-common-file-system-"));
  });

  afterEach(() => {
    rmSync(root, {recursive: true, force: true});
  });

  it("distinguishes files, directories, and missing paths", () => {
    const file = join(root, "file.txt");
    writeFileSync(file, "data");

    expect(nodeFileSystem.isFile(file)).toBe(true);
    expect(nodeFileSystem.isFile(root)).toBe(false);
    expect(nodeFileSystem.isDirectory(root)).toBe(true);
    expect(nodeFileSystem.isDirectory(file)).toBe(false);
    expect(nodeFileSystem.isFile(join(root, "missing"))).toBe(false);
    expect(nodeFileSystem.isDirectory(join(root, "missing"))).toBe(false);
  });

  it("reads a file and throws for one that is absent", () => {
    writeFileSync(join(root, "file.txt"), "data");

    expect(nodeFileSystem.readText(join(root, "file.txt"))).toBe("data");
    expect(() => nodeFileSystem.readText(join(root, "missing"))).toThrow(
      "ENOENT",
    );
  });

  it("lists the entries directly beneath a directory", () => {
    writeFileSync(join(root, "a.txt"), "a");
    nodeFileSystem.makeDirectory(join(root, "nested", "deep"));

    expect(nodeFileSystem.readDirectory(root).toSorted()).toEqual([
      "a.txt",
      "nested",
    ]);
    expect(() => nodeFileSystem.readDirectory(join(root, "missing"))).toThrow(
      "ENOENT",
    );
  });

  it("creates the directories above a file it writes", () => {
    const file = join(root, "created", "nested", "file.txt");

    nodeFileSystem.writeFile(file, "written");

    expect(nodeFileSystem.readText(file)).toBe("written");
    expect(nodeFileSystem.isDirectory(join(root, "created", "nested"))).toBe(
      true,
    );
  });

  it("reports only an executable file as executable", () => {
    const executable = join(root, "run");
    const plain = join(root, "data.txt");
    writeFileSync(executable, "#!/bin/sh\n");
    chmodSync(executable, 0o755);
    writeFileSync(plain, "text");

    expect(nodeFileSystem.isExecutableFile(executable)).toBe(true);
    expect(nodeFileSystem.isExecutableFile(plain)).toBe(false);
    expect(nodeFileSystem.isExecutableFile(join(root, "missing"))).toBe(false);
  });

  it("does not report an executable directory as an executable file", () => {
    // A directory carries the execute bit to allow traversal, so a bare access
    // check would accept one; isExecutableFile has to require a file as well.
    expect(nodeFileSystem.isExecutableFile(root)).toBe(false);
  });

  it("copies a tree byte for byte, creating the directories above the target", () => {
    const binary = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0xff, 0x00]);
    mkdirSync(join(root, "source", "nested"), {recursive: true});
    writeFileSync(join(root, "source", "nested", "image.png"), binary);
    writeFileSync(join(root, "source", "text.md"), "text");

    nodeFileSystem.copyDirectory(
      join(root, "source"),
      join(root, "target", "copy"),
    );

    expect(
      readFileSync(join(root, "target", "copy", "nested", "image.png")),
    ).toEqual(binary);
    expect(
      nodeFileSystem.readText(join(root, "target", "copy", "text.md")),
    ).toBe("text");
  });

  it("reads the bytes of a file without decoding them", () => {
    const file = join(root, "bytes.bin");
    writeFileSync(file, Buffer.from([0xef, 0xbb, 0xbf, 0xff]));

    expect([...nodeFileSystem.readBytes(file)]).toEqual([
      0xef, 0xbb, 0xbf, 0xff,
    ]);
  });

  it("replaces a file and leaves no temporary file", () => {
    const file = join(root, "mirror.json");
    writeFileSync(file, "old");

    nodeFileSystem.replaceFile(file, "new");

    expect(readFileSync(file, "utf8")).toBe("new");
    expect(nodeFileSystem.readDirectory(root)).toEqual(["mirror.json"]);
  });

  it("fails to replace a file in an absent directory and leaves nothing", () => {
    expect(() => {
      nodeFileSystem.replaceFile(join(root, "missing", "a.txt"), "new");
    }).toThrow();
    expect(nodeFileSystem.readDirectory(root)).toEqual([]);
  });
});
