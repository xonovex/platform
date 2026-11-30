import {execFileSync} from "node:child_process";
import {
  accessSync,
  mkdtempSync,
  readdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import {platform, tmpdir} from "node:os";
import {join, resolve} from "node:path";
import type {ExecutableResolver} from "@xonovex/script-moon-common/executable";
import type {RunInstalledCli} from "../installed-cli.js";

export const runInstalledCli =
  (
    resolveExecutable: ExecutableResolver,
    node: string,
    npmScript: string | undefined,
  ): RunInstalledCli =>
  ({packageRoots, command}) => {
    const [executable, ...prefix] = npmScript
      ? ([node, npmScript] as const)
      : ([resolveExecutable("npm")] as const);
    const directory = mkdtempSync(join(tmpdir(), "moon-npm-check-"));
    const npm = (args: readonly string[]): string =>
      execFileSync(executable, [...prefix, "--offline", ...args], {
        cwd: directory,
        encoding: "utf8",
      });

    try {
      writeFileSync(join(directory, "package.json"), '{"private":true}\n');
      npm([
        "pack",
        "--ignore-scripts",
        "--json",
        ...packageRoots.map((root) => resolve(root)),
      ]);
      const tarballs = readdirSync(directory).filter((file) =>
        file.endsWith(".tgz"),
      );
      npm([
        "install",
        "--ignore-scripts",
        "--no-audit",
        "--no-fund",
        ...tarballs.map((file) => join(directory, file)),
      ]);
      const windows = platform() === "win32";
      const shim = join(
        directory,
        "node_modules",
        ".bin",
        windows ? `${command}.cmd` : command,
      );
      if (windows) {
        accessSync(shim);
        return npm(["exec", "--no", "--", command, "--version"]);
      }
      return execFileSync(shim, ["--version"], {
        cwd: directory,
        encoding: "utf8",
      });
    } finally {
      rmSync(directory, {recursive: true, force: true});
    }
  };
