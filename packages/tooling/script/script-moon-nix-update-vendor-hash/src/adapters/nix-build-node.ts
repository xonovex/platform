import {spawnSync} from "node:child_process";
import type {ExecutableResolver} from "@xonovex/script-moon-common/executable";

/**
 * Builds the Go module set of a tool of the flake in rootDir and returns what
 * nix wrote to stderr, which holds the hash mismatch when the declared hash is
 * wrong.
 */
export const nixGoModulesBuild =
  (resolveExecutable: ExecutableResolver) =>
  (rootDir: string, tool: string): string =>
    spawnSync(
      resolveExecutable("nix"),
      ["build", "--no-link", `.#${tool}.goModules`],
      {cwd: rootDir, encoding: "utf8", maxBuffer: 16 * 1024 * 1024},
    ).stderr;
