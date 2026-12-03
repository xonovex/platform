import {execFile, spawn, type ChildProcess} from "node:child_process";
import {cp, mkdtemp, rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {createInterface} from "node:readline";
import type {AgentTrack} from "../ports.js";

export interface AgentTrackOptions {
  readonly binary: string;
  /** The skills directory of the workflow plugin, which holds the schemas. */
  readonly skills: string;
  /** The bundle to copy. */
  readonly source: string;
  /** The relative path of the copy, which the commands name. */
  readonly bundle: string;
  readonly environment: Readonly<Record<string, string | undefined>>;
}

export interface AgentTrackProcess extends AgentTrack {
  /** Stops every server and removes the directory of the run. */
  readonly close: () => Promise<void>;
}

const run = (
  binary: string,
  args: readonly string[],
  options: {
    readonly cwd: string;
    readonly env: Record<string, string | undefined>;
  },
): Promise<string> =>
  new Promise((resolve, reject) => {
    execFile(binary, args, options, (error, stdout) => {
      if (error) reject(new Error(error.message, {cause: error}));
      else resolve(stdout);
    });
  });

/**
 * Runs agent-track on a copy of the bundle in a directory of its own, with a
 * home of its own, so it reads and writes no state of the user.
 */
export const startAgentTrack = async (
  options: AgentTrackOptions,
): Promise<AgentTrackProcess> => {
  const work = await mkdtemp(join(tmpdir(), "agent-track-screenshots-"));
  const home = join(work, "home");
  await cp(options.source, join(work, options.bundle), {recursive: true});
  const env = {
    ...options.environment,
    HOME: home,
    XDG_CONFIG_HOME: join(home, "config"),
    XDG_STATE_HOME: join(home, "state"),
    XDG_CACHE_HOME: join(home, "cache"),
    XDG_DATA_HOME: join(home, "data"),
  };
  // The schemas of the checkout stand in for the plugin that the README
  // installs, so the output is the one that the reader sees.
  const args = (command: string): string[] => [
    command,
    "--skills",
    options.skills,
    options.bundle,
  ];
  const servers: ChildProcess[] = [];
  return {
    status: () => run(options.binary, args("status"), {cwd: work, env}),
    serve: () =>
      new Promise((resolve, reject) => {
        const server = spawn(options.binary, args("serve"), {
          cwd: work,
          env,
          stdio: ["ignore", "pipe", "inherit"],
        });
        servers.push(server);
        createInterface({input: server.stdout}).once("line", (line) => {
          resolve(line.trim());
        });
        server.once("exit", (code) => {
          reject(
            new Error(
              `agent-track serve ended with ${String(code)} before it printed its URL`,
            ),
          );
        });
      }),
    close: async () => {
      for (const server of servers) server.kill("SIGINT");
      await rm(work, {recursive: true, force: true});
    },
  };
};
