import {join} from "node:path";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import {
  boldFontFile,
  bundle,
  imagesDirectory,
  pageShots,
  regularFontFile,
  statusFile,
  tokensFile,
} from "./plan.js";
import type {AgentTrack, Camera} from "./ports.js";
import {terminalPage, windowSelector} from "./terminal.js";

export interface CaptureDependencies {
  readonly fs: FileSystem;
  readonly agentTrack: AgentTrack;
  readonly camera: Camera;
}

/**
 * Photographs the output of agent-track status and the pages of agent-track
 * serve, and returns the images it wrote, relative to root.
 */
export const capture = async (
  root: string,
  dependencies: CaptureDependencies,
): Promise<readonly string[]> => {
  const {fs, agentTrack, camera} = dependencies;
  const images = join(root, imagesDirectory);
  const html = terminalPage({
    command: `agent-track status ${bundle}`,
    output: await agentTrack.status(),
    tokens: fs.readText(join(root, tokensFile)),
    regularFont: fs.readBytes(join(root, regularFontFile)),
    boldFont: fs.readBytes(join(root, boldFontFile)),
  });
  await camera.photographHtml(html, windowSelector, join(images, statusFile));
  const entry = await agentTrack.serve();
  const {origin} = new URL(entry);
  await camera.photographSite(
    entry,
    pageShots.map((shot) => ({
      url: origin + shot.path,
      file: join(images, shot.file),
      fullPage: shot.fullPage,
    })),
  );
  return [statusFile, ...pageShots.map((shot) => shot.file)].map((file) =>
    join(imagesDirectory, file),
  );
};
