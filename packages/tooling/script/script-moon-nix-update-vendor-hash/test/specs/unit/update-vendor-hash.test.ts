import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {describe, expect, it} from "vitest";
import {main} from "../../../src/update-vendor-hash.js";

const path = "/repo/nix/cli-tools.json";

const toolsText = `${JSON.stringify(
  {
    "agent-audit": {
      directory: "packages/audit",
      versionPackage: "internal/cmd",
      vendorHash: "sha256-old-audit",
    },
    "agent-eval": {
      directory: "packages/eval",
      versionPackage: "main",
      vendorHash: "sha256-old-eval",
    },
  },
  null,
  2,
)}\n`;

const logFor = (hash: string): string =>
  `error: hash mismatch in fixed-output derivation:\n  specified: sha256-AAAA=\n     got:    ${hash}\n`;

const setup = () => {
  const fs = memoryFileSystem({
    files: {[path]: toolsText},
    directories: ["/repo/.moon"],
  });
  const output = memoryOutput();
  const builds: {rootDir: string; tool: string; hashInFile: string}[] = [];
  const buildGoModules = (rootDir: string, tool: string): string => {
    const declared = JSON.parse(fs.readText(path)) as Record<
      string,
      {vendorHash: string}
    >;
    builds.push({rootDir, tool, hashInFile: declared[tool]?.vendorHash ?? ""});
    return logFor(`sha256-${tool.replaceAll("-", "")}New=`);
  };
  return {fs, output, builds, buildGoModules};
};

const hashes = (text: string): Record<string, string> =>
  Object.fromEntries(
    Object.entries(
      JSON.parse(text) as Record<string, {vendorHash: string}>,
    ).map(([name, tool]) => [name, tool.vendorHash]),
  );

describe("moon-nix-update-vendor-hash", () => {
  it("refreshes every tool from a build with an empty hash", () => {
    const {fs, output, builds, buildGoModules} = setup();

    const code = main([], "/repo/packages/x", {buildGoModules, fs, output});

    expect(code).toBe(0);
    expect(builds).toEqual([
      {rootDir: "/repo", tool: "agent-audit", hashInFile: ""},
      {rootDir: "/repo", tool: "agent-eval", hashInFile: ""},
    ]);
    expect(hashes(fs.readText(path))).toEqual({
      "agent-audit": "sha256-agentauditNew=",
      "agent-eval": "sha256-agentevalNew=",
    });
    expect(output.stdoutLines()).toEqual([
      "agent-audit: sha256-agentauditNew=",
      "agent-eval: sha256-agentevalNew=",
    ]);
  });

  it("refreshes only the named tools", () => {
    const {fs, output, buildGoModules} = setup();

    main(["agent-eval"], "/repo", {buildGoModules, fs, output});

    expect(hashes(fs.readText(path))).toEqual({
      "agent-audit": "sha256-old-audit",
      "agent-eval": "sha256-agentevalNew=",
    });
  });

  it("restores the file and fails when the build reports no hash", () => {
    const {fs, output} = setup();

    expect(() =>
      main(["agent-eval"], "/repo", {
        buildGoModules: () => "error: unable to download\n",
        fs,
        output,
      }),
    ).toThrow(/found 0:/);
    expect(fs.readText(path)).toBe(toolsText);
  });

  it("prints the help and builds nothing", () => {
    const {fs, output, builds, buildGoModules} = setup();

    const code = main(["--help"], "/repo", {buildGoModules, fs, output});

    expect(code).toBe(0);
    expect(output.stdoutLines()[0]).toMatch(
      /^Usage: moon-nix-update-vendor-hash/,
    );
    expect(builds).toEqual([]);
  });
});
