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
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {findExecutable} from "@xonovex/script-moon-common/executable";
import {afterEach, beforeEach, describe, expect, it} from "vitest";
import {nixGoModulesBuild} from "../../../src/adapters/nix-build-node.js";
import {main} from "../../../src/update-vendor-hash.js";

// Drives main through the real disk adapter and the real nix adapter, with a
// fake nix on the search path that answers like a fixed-output hash mismatch
// and records the arguments and the directory it ran with.
describe("update vendor hash", () => {
  let root: string;
  let bin: string;

  const toolsPath = (): string => join(root, "nix", "cli-tools.json");

  beforeEach(() => {
    root = mkdtempSync(join(tmpdir(), "update-vendor-hash-"));
    bin = join(root, "bin");
    mkdirSync(join(root, ".moon"));
    mkdirSync(join(root, "nix"));
    mkdirSync(bin);
    writeFileSync(
      toolsPath(),
      `${JSON.stringify({"agent-x": {directory: "x", versionPackage: "main", vendorHash: "sha256-old="}}, null, 2)}\n`,
    );
    writeFileSync(
      join(bin, "nix"),
      [
        "#!/bin/sh",
        String.raw`printf '%s %s\n' "$PWD" "$*" > "${join(root, "nix-call")}"`,
        "echo 'error: hash mismatch in fixed-output derivation:' >&2",
        "echo '         specified: sha256-AAAA=' >&2",
        "echo '            got:    sha256-fresh=' >&2",
        "exit 1",
        "",
      ].join("\n"),
    );
    chmodSync(join(bin, "nix"), 0o755);
  });

  afterEach(() => {
    rmSync(root, {recursive: true, force: true});
  });

  it("writes the hash that nix reports for the module set", () => {
    const output = memoryOutput();
    const resolveExecutable = (name: string): string =>
      findExecutable(
        name,
        {searchPath: bin, extensions: undefined, platform: process.platform},
        nodeFileSystem,
      );

    const code = main([], join(root, "nix"), {
      buildGoModules: nixGoModulesBuild(resolveExecutable),
      fs: nodeFileSystem,
      output,
    });

    expect(code).toBe(0);
    expect(output.stdoutLines()).toEqual(["agent-x: sha256-fresh="]);
    expect(JSON.parse(readFileSync(toolsPath(), "utf8"))).toEqual({
      "agent-x": {
        directory: "x",
        versionPackage: "main",
        vendorHash: "sha256-fresh=",
      },
    });
    expect(readFileSync(join(root, "nix-call"), "utf8")).toBe(
      `${root} build --no-link .#agent-x.goModules\n`,
    );
  });
});
