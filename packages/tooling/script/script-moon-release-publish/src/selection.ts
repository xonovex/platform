import {z} from "zod";

const TasksQuerySchema = z.object({
  tasks: z.record(z.string().min(1), z.unknown()),
});

const ProjectsQuerySchema = z.object({
  projects: z.array(
    z.looseObject({
      id: z.string().min(1),
      source: z.string().min(1),
      config: z.looseObject({tags: z.array(z.string()).optional()}),
    }),
  ),
});

export interface ReleaseProject {
  readonly id: string;
  readonly source: string;
  readonly tags: readonly string[];
}

export interface ReleaseTarget {
  /** The Moon target to run, `<project>:<task>`. */
  readonly target: string;
  /** The directory of the package.json that names what the target releases. */
  readonly packageRoot: string;
}

const parseJson = (text: string, what: string): unknown => {
  try {
    return JSON.parse(text) as unknown;
  } catch (error) {
    throw new Error(`invalid ${what}: malformed JSON`, {cause: error});
  }
};

const parseWith = <T>(schema: z.ZodType<T>, text: string, what: string): T => {
  const result = schema.safeParse(parseJson(text, what));
  if (!result.success) {
    throw new Error(`invalid ${what}: ${z.prettifyError(result.error)}`);
  }
  return result.data;
};

/** The IDs of the projects in the output of `moon query tasks`. */
export const parseTaskProjectIds = (text: string): readonly string[] =>
  Object.keys(
    parseWith(TasksQuerySchema, text, "Moon task query output").tasks,
  );

/** The projects in the output of `moon query projects`, with their tags. */
export const parseReleaseProjects = (text: string): readonly ReleaseProject[] =>
  parseWith(
    ProjectsQuerySchema,
    text,
    "Moon project query output",
  ).projects.map(({id, source, config}) => ({
    id,
    source,
    tags: config.tags ?? [],
  }));

// A github-release project publishes the binaries of the package whose source
// its own source extends with -github, so that package names the release.
export const selectReleaseTargets = (
  task: string,
  base: string,
  projectIds: readonly string[],
  projects: readonly ReleaseProject[],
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
  const result = ManifestSchema.safeParse(parseJson(text, path));
  if (!result.success) {
    throw new Error(`${path} must declare a name and a version`);
  }
  return `${result.data.name}@${result.data.version}`;
};
