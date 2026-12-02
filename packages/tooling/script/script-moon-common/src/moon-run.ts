/** The targets of one `moon run`, and how it runs them. */
export interface MoonRunRequest {
  readonly targets: readonly string[];
  /** Runs only what changed from base to head, when both are given. */
  readonly affected?: {readonly base: string; readonly head: string};
  /** Runs at most this many tasks at a time. */
  readonly concurrency?: number;
  /** Colors the output even when it goes to a pipe. */
  readonly color?: boolean;
}

/** Runs the targets in a workspace, and throws when one fails. */
export type MoonTargetRunner = (
  rootDir: string,
  request: MoonRunRequest,
) => void;

/** The arguments of `moon` for the request. */
export const moonRunArguments = (
  request: MoonRunRequest,
): readonly string[] => [
  "run",
  ...(request.color === true ? ["--color"] : []),
  ...(request.concurrency === undefined
    ? []
    : ["--concurrency", String(request.concurrency)]),
  ...(request.affected === undefined
    ? []
    : ["--base", request.affected.base, "--head", request.affected.head]),
  ...request.targets,
];
