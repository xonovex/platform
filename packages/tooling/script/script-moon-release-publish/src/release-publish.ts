import {join} from "node:path";
import {parseCliArgs} from "@xonovex/script-moon-common/cli-args";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import type {Output} from "@xonovex/script-moon-common/output";
import {findWorkspaceRoot} from "@xonovex/script-moon-common/workspace";
import {
  manifestIdentity,
  parseReleaseProjects,
  parseTaskProjectIds,
  selectReleaseTargets,
} from "./selection.js";

export interface ReleasePublishDependencies {
  /** The output of `moon query tasks` for the task, affected since base. */
  readonly queryAffectedTasks: (
    rootDir: string,
    task: string,
    base: string,
  ) => string;
  /** The output of `moon query projects`. */
  readonly queryProjects: (rootDir: string) => string;
  /** Runs the targets one at a time, affected from base to HEAD. */
  readonly runTargets: (
    rootDir: string,
    base: string,
    targets: readonly string[],
  ) => void;
  readonly fs: FileSystem;
  readonly output: Output;
}

const cliSpec = {
  name: "moon-release-publish",
  description:
    "Publish every release project that changed since a base commit: npm packages and GitHub releases",
  options: {
    base: {
      type: "string" as const,
      short: "b",
      description: "The commit before the release changes",
    },
    "dry-run": {
      type: "boolean" as const,
      short: "d",
      description: "Run the dry-run publish of each target",
    },
  },
};

// The selection asks for the projects whose ci-publish task is affected, and
// the dry run then runs ci-publish-dry-run on the same projects.
const selectionTask = "ci-publish";

export const main = (
  argv: readonly string[],
  startDirectory: string,
  dependencies: ReleasePublishDependencies,
): number => {
  const args = parseCliArgs(cliSpec, argv);
  if (args.kind === "help") {
    dependencies.output.stdout(args.text);
    return 0;
  }
  const base = args.values.base;
  if (typeof base !== "string" || base.length === 0) {
    throw new Error("moon-release-publish needs --base <commit>");
  }
  const task =
    args.values["dry-run"] === true ? "ci-publish-dry-run" : "ci-publish";
  const {fs, output} = dependencies;
  const rootDir = findWorkspaceRoot(startDirectory, fs);
  const selection = selectReleaseTargets(
    task,
    base,
    parseTaskProjectIds(
      dependencies.queryAffectedTasks(rootDir, selectionTask, base),
    ),
    parseReleaseProjects(dependencies.queryProjects(rootDir)),
  );
  output.stdout(`Release targets changed since ${base}:`);
  for (const {target, packageRoot} of selection) {
    const manifest = join(packageRoot, "package.json");
    const identity = manifestIdentity(
      fs.readText(join(rootDir, manifest)),
      manifest,
    );
    output.stdout(`  ${target} (${identity})`);
  }
  dependencies.runTargets(
    rootDir,
    base,
    selection.map(({target}) => target),
  );
  return 0;
};
