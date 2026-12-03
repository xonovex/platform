/** A page of agent-track serve to photograph, and the image it becomes. */
export interface PageShot {
  readonly file: string;
  readonly path: string;
  readonly fullPage: boolean;
}

// Paths relative to the workspace root.
export const imagesDirectory = "packages/asset/asset-images";
const pluginDirectory = "packages/runtime/plugin/plugin-workflow";
export const exampleBundle = pluginDirectory + "/examples/saved-searches";
export const skillsDirectory = pluginDirectory + "/skills";
const designSystem = "packages/asset/asset-brand/design-system";
export const tokensFile = designSystem + "/tokens.css";
export const regularFontFile =
  designSystem + "/assets/fonts/JetBrainsMonoNL-Regular.ttf";
export const boldFontFile =
  designSystem + "/assets/fonts/JetBrainsMonoNL-Bold.ttf";

/** The bundle path that the README tells the reader to pass. */
export const bundle = "plans/saved-searches";

export const statusFile = "agent-track-status.png";

export const pageShots: readonly PageShot[] = [
  {file: "agent-track-overview.png", path: "/", fullPage: false},
  {file: "agent-track-work.png", path: "/work/", fullPage: false},
  // The flow page is taller than the window, and the image shows all of it.
  {file: "agent-track-flow.png", path: "/flow/", fullPage: true},
];

// The pages show each instant in the time zone of the browser and each age
// against its clock. Two days after the last date of the example bundle, the
// ages read in days, and every capture shows the same words.
export const clock = "2026-11-28T12:00:00Z";
export const timezone = "UTC";

// The documents that embed the images keep their layout while these stay.
export const viewport = {width: 1280, height: 800} as const;
export const deviceScaleFactor = 2;

/** The pause button of the live updates shows once the script of a page runs. */
export const readySelector = "[data-live-pause]:not([hidden])";

// The footer shows when the server read the bundle, by the clock of the host,
// which no capture can fix, so the images leave its text out.
export const hiddenSelector = ".page-footer__text";
