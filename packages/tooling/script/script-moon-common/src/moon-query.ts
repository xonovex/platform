import {join} from "node:path";
import {z} from "zod";
import type {FileSystem} from "./file-system.js";

const MoonQuerySchema = z.object({
  projects: z.array(
    z.looseObject({
      id: z.string().min(1),
      source: z.string().min(1),
      config: z.looseObject({tags: z.array(z.string()).optional()}).optional(),
    }),
  ),
});

const MoonTaskQuerySchema = z.object({
  tasks: z.record(z.string().min(1), z.unknown()),
});

/** A workspace project: its ID, its directory from the root, and its tags. */
export interface MoonProject {
  readonly id: string;
  readonly source: string;
  readonly tags: readonly string[];
}

/** The tasks a query asks for, and the commits between which they changed. */
export interface MoonAffectedQuery {
  readonly task: string;
  readonly base: string;
  readonly head: string;
}

const parseQuery = <T>(
  schema: z.ZodType<T>,
  output: string,
  what: string,
): T => {
  let value: unknown;
  try {
    value = JSON.parse(output);
  } catch (error) {
    throw new Error(`invalid Moon ${what} query output: malformed JSON`, {
      cause: error,
    });
  }
  const result = schema.safeParse(value);
  if (!result.success) {
    throw new Error(
      `invalid Moon ${what} query output: ${z.prettifyError(result.error)}`,
    );
  }
  return result.data;
};

export const parseMoonProjects = (output: string): readonly MoonProject[] =>
  parseQuery(MoonQuerySchema, output, "project").projects.map(
    ({id, source, config}) => ({id, source, tags: config?.tags ?? []}),
  );

/** The IDs, in name order, of the projects in a `moon query tasks` output. */
export const parseMoonTaskProjectIds = (output: string): readonly string[] =>
  Object.keys(parseQuery(MoonTaskQuerySchema, output, "task").tasks).toSorted();

/** The package.json of every project that has one, as absolute paths. */
export const packageJsonPaths = (
  rootDir: string,
  projects: readonly MoonProject[],
  fs: FileSystem,
): readonly string[] =>
  projects
    .map((project) => join(rootDir, project.source, "package.json"))
    .filter((path) => fs.isFile(path));
