import type {MoonProject} from "@xonovex/script-moon-common/moon-query";
import {z} from "zod";

export interface ReleaseTarget {
  /** The Moon target to run, `<project>:<task>`. */
  readonly target: string;
  /** The directory of the package.json that names what the target releases. */
  readonly packageRoot: string;
}

// A github-release project publishes the binaries of the package whose source
// its own source extends with -github, so that package names the release.
export const selectReleaseTargets = (
  task: string,
  base: string,
  projectIds: readonly string[],
  projects: readonly MoonProject[],
): readonly ReleaseTarget[] => {
  if (projectIds.length === 0) {
    throw new Error(
      `No ${task} targets changed since ${base}. Choose a base before the intended release changes.`,
    );
  }
  const byId = new Map(projects.map((project) => [project.id, project]));
  return projectIds.toSorted().map((id) => {
    const project = byId.get(id);
    if (project === undefined) throw new Error(`Unknown release project ${id}`);
    return {
      target: `${id}:${task}`,
      packageRoot: project.tags.includes("github-release")
        ? project.source.replace(/-github$/, "")
        : project.source,
    };
  });
};

const ManifestSchema = z.looseObject({
  name: z.string().min(1),
  version: z.string().min(1),
});

/** The `name@version` that the package.json at path declares. */
export const manifestIdentity = (text: string, path: string): string => {
  let value: unknown;
  try {
    value = JSON.parse(text);
  } catch (error) {
    throw new Error(`invalid ${path}: malformed JSON`, {cause: error});
  }
  const result = ManifestSchema.safeParse(value);
  if (!result.success) {
    throw new Error(`${path} must declare a name and a version`);
  }
  return `${result.data.name}@${result.data.version}`;
};
