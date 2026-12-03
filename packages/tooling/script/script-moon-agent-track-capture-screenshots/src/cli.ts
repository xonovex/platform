import {parseCliArgs} from "@xonovex/script-moon-common/cli-args";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import {
  errorLine,
  infoLine,
  successLine,
} from "@xonovex/script-moon-common/logging";
import type {Output} from "@xonovex/script-moon-common/output";
import {capture} from "./capture.js";
import type {Session} from "./ports.js";

const cliSpec = {
  name: "moon-agent-track-capture-screenshots",
  description:
    "Capture the Agent Track screenshots of the documentation from the saved-searches example bundle",
  options: {
    binary: {
      type: "string",
      description: "The agent-track binary to run",
    },
  },
} as const;

export interface CaptureScreenshotsDependencies {
  readonly fs: FileSystem;
  readonly output: Output;
  /** Starts agent-track and the browser for the binary. */
  readonly start: (binary: string) => Promise<Session>;
}

/** Captures the screenshots and returns the exit code. */
export const main = async (
  argv: readonly string[],
  root: string,
  dependencies: CaptureScreenshotsDependencies,
): Promise<number> => {
  const {fs, output, start} = dependencies;
  const args = parseCliArgs(cliSpec, argv);
  if (args.kind === "help") {
    output.stdout(args.text);
    return 0;
  }
  const binary = args.values.binary;
  if (typeof binary !== "string" || binary.length === 0) {
    output.stderr(errorLine("--binary <path> is required"));
    return 1;
  }
  const session = await start(binary);
  try {
    const files = await capture(root, {
      fs,
      agentTrack: session.agentTrack,
      camera: session.camera,
    });
    for (const file of files) output.stdout(infoLine(`Wrote ${file}`));
    output.stdout(successLine(`Captured ${String(files.length)} screenshots.`));
    return 0;
  } finally {
    await session.close();
  }
};
