import {join} from "node:path";
import {parseCliArgs} from "@xonovex/script-moon-common/cli-args";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import type {
  MoonAffectedQuery,
  MoonProject,
} from "@xonovex/script-moon-common/moon-query";
import type {MoonTargetRunner} from "@xonovex/script-moon-common/moon-run";
import type {Output} from "@xonovex/script-moon-common/output";
import {findWorkspaceRoot} from "@xonovex/script-moon-common/workspace";
import {manifestIdentity, selectReleaseTargets} from "./selection.js";

export interface ReleasePublishDependencies {
  readonly listAffectedProjects: (
    rootDir: string,
    query: MoonAffectedQuery,
  ) => readonly string[];
  readonly listProjects: (rootDir: string) => readonly MoonProject[];
  readonly runTargets: MoonTargetRunner;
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
  const affected = {base, head: "HEAD"};
  const selection = selectReleaseTargets(
    task,
    base,
    dependencies.listAffectedProjects(rootDir, {
      task: selectionTask,
      ...affected,
    }),
    dependencies.listProjects(rootDir),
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
  // One target at a time, so a release that fails stops the ones after it.
  dependencies.runTargets(rootDir, {
    targets: selection.map(({target}) => target),
    affected,
    concurrency: 1,
    color: true,
  });
  return 0;
};
