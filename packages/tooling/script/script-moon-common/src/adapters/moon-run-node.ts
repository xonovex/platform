import {execFileSync} from "node:child_process";
import type {ExecutableResolver} from "../executable.js";
import {moonRunArguments, type MoonTargetRunner} from "../moon-run.js";

/** Runs moon in rootDir with the output of the current process. */
export const runMoonTargets =
  (resolveExecutable: ExecutableResolver): MoonTargetRunner =>
  (rootDir, request) => {
    execFileSync(
      resolveExecutable("npx"),
      ["moon", ...moonRunArguments(request)],
      {cwd: rootDir, stdio: "inherit"},
    );
  };
