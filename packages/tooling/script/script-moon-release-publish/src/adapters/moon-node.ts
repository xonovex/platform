import {execFileSync} from "node:child_process";
import type {ExecutableResolver} from "@xonovex/script-moon-common/executable";

const query = (
  resolveExecutable: ExecutableResolver,
  rootDir: string,
  args: readonly string[],
  env: NodeJS.ProcessEnv,
): string =>
  execFileSync(resolveExecutable("npx"), ["moon", "query", ...args], {
    cwd: rootDir,
    encoding: "utf8",
    env,
    maxBuffer: 16 * 1024 * 1024,
    stdio: ["ignore", "pipe", "inherit"],
  });

/** Lists the projects whose task is affected between base and HEAD. */
export const moonAffectedTasksQuery =
  (resolveExecutable: ExecutableResolver, env: NodeJS.ProcessEnv) =>
  (rootDir: string, task: string, base: string): string =>
    query(
      resolveExecutable,
      rootDir,
      ["tasks", "--id", task, "--affected=remote"],
      {...env, MOON_BASE: base, MOON_HEAD: "HEAD"},
    );

export const moonProjectsQuery =
  (resolveExecutable: ExecutableResolver, env: NodeJS.ProcessEnv) =>
  (rootDir: string): string =>
    query(resolveExecutable, rootDir, ["projects"], env);

// One target at a time, so a release that fails stops the ones after it.
export const moonTargetsRun =
  (resolveExecutable: ExecutableResolver) =>
  (rootDir: string, base: string, targets: readonly string[]): void => {
    execFileSync(
      resolveExecutable("npx"),
      [
        "moon",
        "run",
        "--color",
        "--concurrency",
        "1",
        "--base",
        base,
        "--head",
        "HEAD",
        ...targets,
      ],
      {cwd: rootDir, stdio: "inherit"},
    );
  };
