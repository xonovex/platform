#!/usr/bin/env node
import {join} from "node:path";
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {errorLine} from "@xonovex/script-moon-common/logging";
import {findWorkspaceRoot} from "@xonovex/script-moon-common/workspace";
import {startAgentTrack} from "./adapters/agent-track-process.js";
import {startCamera} from "./adapters/camera-chromium.js";
import {main} from "./cli.js";
import {
  bundle,
  clock,
  deviceScaleFactor,
  exampleBundle,
  hiddenSelector,
  readySelector,
  skillsDirectory,
  timezone,
  viewport,
} from "./plan.js";
import type {Session} from "./ports.js";

const starter =
  (root: string) =>
  async (binary: string): Promise<Session> => {
    const agentTrack = await startAgentTrack({
      binary,
      skills: join(root, skillsDirectory),
      source: join(root, exampleBundle),
      bundle,
      environment: process.env,
    });
    try {
      const camera = await startCamera({
        viewport,
        deviceScaleFactor,
        timezone,
        clock,
        ready: readySelector,
        hidden: hiddenSelector,
      });
      return {
        agentTrack,
        camera,
        close: async () => {
          await camera.close();
          await agentTrack.close();
        },
      };
    } catch (error: unknown) {
      await agentTrack.close();
      throw error;
    }
  };

try {
  const root = findWorkspaceRoot(import.meta.dirname, nodeFileSystem);
  process.exitCode = await main(process.argv.slice(2), root, {
    fs: nodeFileSystem,
    output: processOutput,
    start: starter(root),
  });
} catch (error: unknown) {
  processOutput.stderr(
    errorLine(error instanceof Error ? error.message : String(error)),
  );
  process.exitCode = 1;
}
