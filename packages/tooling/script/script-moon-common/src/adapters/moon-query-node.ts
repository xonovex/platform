import {execFileSync} from "node:child_process";
import type {ExecutableResolver} from "../executable.js";
import {
  parseMoonProjects,
  parseMoonTaskProjectIds,
  type MoonAffectedQuery,
  type MoonProject,
} from "../moon-query.js";

const queryMoon = (
  resolveExecutable: ExecutableResolver,
  rootDir: string,
  args: readonly string[],
  env: NodeJS.ProcessEnv = process.env,
): string =>
  execFileSync(resolveExecutable("npx"), ["moon", "query", ...args], {
    encoding: "utf8",
    maxBuffer: 16 * 1024 * 1024,
    cwd: rootDir,
    env,
    stdio: ["ignore", "pipe", "inherit"],
  });

/** Lists the workspace projects by running moon in rootDir. */
export const queryMoonProjects =
  (resolveExecutable: ExecutableResolver) =>
  (rootDir: string): readonly MoonProject[] =>
    parseMoonProjects(queryMoon(resolveExecutable, rootDir, ["projects"]));

/** Lists the projects whose task changed between the commits of the query. */
export const queryMoonAffectedProjects =
  (resolveExecutable: ExecutableResolver) =>
  (rootDir: string, query: MoonAffectedQuery): readonly string[] =>
    parseMoonTaskProjectIds(
      queryMoon(
        resolveExecutable,
        rootDir,
        ["tasks", "--id", query.task, "--affected=remote"],
        {...process.env, MOON_BASE: query.base, MOON_HEAD: query.head},
      ),
    );
