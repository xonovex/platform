import {afterEach, describe, expect, it, vi} from "vitest";
import type {CaptureScreenshotsDependencies} from "../../../src/cli.js";

const mocks = vi.hoisted(() => ({
  main: vi.fn<
    (
      argv: readonly string[],
      root: string,
      dependencies: CaptureScreenshotsDependencies,
    ) => Promise<number>
  >(),
  stderr: vi.fn<(line: string) => void>(),
  startAgentTrack: vi.fn(),
  startCamera: vi.fn(),
  order: [] as string[],
}));

vi.mock("../../../src/cli.js", () => ({main: mocks.main}));
vi.mock("../../../src/adapters/agent-track-process.js", () => ({
  startAgentTrack: mocks.startAgentTrack,
}));
vi.mock("../../../src/adapters/camera-chromium.js", () => ({
  startCamera: mocks.startCamera,
}));
vi.mock("@xonovex/script-moon-common/workspace", () => ({
  findWorkspaceRoot: () => "/repository",
}));
vi.mock("@xonovex/script-moon-common/adapters/output-node", () => ({
  processOutput: {stdout: vi.fn(), stderr: mocks.stderr},
}));

const originalExitCode = process.exitCode;

// The entry point runs on import, so each case resets the module registry and
// restores the exit code it sets.
const runEntryPoint = async (): Promise<void> => {
  await import("../../../src/index.js");
};

const agentTrack = {
  status: vi.fn(),
  serve: vi.fn(),
  close: vi.fn(() => {
    mocks.order.push("agent-track");
    return Promise.resolve();
  }),
};
const camera = {
  photographHtml: vi.fn(),
  photographSite: vi.fn(),
  close: vi.fn(() => {
    mocks.order.push("camera");
    return Promise.resolve();
  }),
};

afterEach(() => {
  process.exitCode = originalExitCode;
  mocks.order.length = 0;
  vi.resetModules();
  vi.clearAllMocks();
});

describe("capture screenshots entry point", () => {
  it("passes the arguments and the root, and sets the exit code main returns", async () => {
    mocks.main.mockResolvedValue(0);

    await runEntryPoint();

    expect(mocks.main.mock.calls[0]?.[0]).toEqual(process.argv.slice(2));
    expect(mocks.main.mock.calls[0]?.[1]).toBe("/repository");
    expect(process.exitCode).toBe(0);
  });

  it("starts agent-track on the example bundle and the camera, and stops the camera first", async () => {
    mocks.startAgentTrack.mockResolvedValue(agentTrack);
    mocks.startCamera.mockResolvedValue(camera);
    mocks.main.mockImplementation(async (_argv, _root, dependencies) => {
      const session = await dependencies.start("/bin/agent-track");
      expect(session.agentTrack).toBe(agentTrack);
      expect(session.camera).toBe(camera);
      await session.close();
      return 0;
    });

    await runEntryPoint();

    expect(mocks.startAgentTrack).toHaveBeenCalledWith({
      binary: "/bin/agent-track",
      skills: "/repository/packages/runtime/plugin/plugin-workflow/skills",
      source:
        "/repository/packages/runtime/plugin/plugin-workflow/examples/saved-searches",
      bundle: "plans/saved-searches",
      environment: process.env,
    });
    expect(mocks.startCamera).toHaveBeenCalledWith({
      viewport: {width: 1280, height: 800},
      deviceScaleFactor: 2,
      timezone: "UTC",
      clock: "2026-11-28T12:00:00Z",
      ready: "[data-live-pause]:not([hidden])",
      hidden: ".page-footer__text",
    });
    expect(mocks.order).toEqual(["camera", "agent-track"]);
  });

  it("stops agent-track and exits 1 when the browser does not start", async () => {
    mocks.startAgentTrack.mockResolvedValue(agentTrack);
    mocks.startCamera.mockRejectedValue(new Error("no browser"));
    mocks.main.mockImplementation(async (_argv, _root, dependencies) => {
      await dependencies.start("/bin/agent-track");
      return 0;
    });

    await runEntryPoint();

    expect(mocks.order).toEqual(["agent-track"]);
    expect(mocks.stderr.mock.calls[0]?.[0]).toContain("no browser");
    expect(process.exitCode).toBe(1);
  });

  it("reports a thrown value that is not an Error", async () => {
    mocks.main.mockRejectedValue("plain failure");

    await runEntryPoint();

    expect(mocks.stderr.mock.calls[0]?.[0]).toContain("plain failure");
    expect(process.exitCode).toBe(1);
  });
});
