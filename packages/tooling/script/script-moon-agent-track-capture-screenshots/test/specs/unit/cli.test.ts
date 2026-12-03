import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {memoryOutput} from "@xonovex/script-moon-common/adapters/output-memory";
import {describe, expect, it, vi} from "vitest";
import {main} from "../../../src/cli.js";
import {boldFontFile, regularFontFile, tokensFile} from "../../../src/plan.js";
import type {Session} from "../../../src/ports.js";

const root = "/repository";
const fs = memoryFileSystem({
  files: {
    [`${root}/${tokensFile}`]: ":root {}",
    [`${root}/${regularFontFile}`]: "regular",
    [`${root}/${boldFontFile}`]: "bold",
  },
});

const session = (status: () => Promise<string>): Session => ({
  agentTrack: {
    status,
    serve: () => Promise.resolve("http://127.0.0.1:4100/?token=secret"),
  },
  camera: {
    photographHtml: () => Promise.resolve(),
    photographSite: () => Promise.resolve(),
  },
  close: vi.fn(() => Promise.resolve()),
});

describe("main", () => {
  it("prints the help and starts nothing", async () => {
    const output = memoryOutput();
    const start = vi.fn<(binary: string) => Promise<Session>>();

    const code = await main(["--help"], root, {fs, output, start});

    expect(code).toBe(0);
    expect(output.stdoutLines().join("\n")).toContain(
      "moon-agent-track-capture-screenshots",
    );
    expect(start).not.toHaveBeenCalled();
  });

  it.each([[[]], [["--binary", ""]]])(
    "refuses a run without a binary: %j",
    async (argv) => {
      const output = memoryOutput();
      const start = vi.fn<(binary: string) => Promise<Session>>();

      const code = await main(argv, root, {fs, output, start});

      expect(code).toBe(1);
      expect(output.stderrLines().join("\n")).toContain(
        "--binary <path> is required",
      );
      expect(start).not.toHaveBeenCalled();
    },
  );

  it("captures with the binary, reports each image and stops the session", async () => {
    const output = memoryOutput();
    const running = session(() => Promise.resolve("status\n"));
    const start = vi.fn(() => Promise.resolve(running));

    const code = await main(["--binary", "/bin/agent-track"], root, {
      fs,
      output,
      start,
    });

    expect(code).toBe(0);
    expect(start).toHaveBeenCalledWith("/bin/agent-track");
    const lines = output.stdoutLines().join("\n");
    expect(lines).toContain(
      "Wrote packages/asset/asset-images/agent-track-flow.png",
    );
    expect(lines).toContain("Captured 4 screenshots.");
    expect(running.close).toHaveBeenCalledOnce();
  });

  it("stops the session when a capture fails", async () => {
    const running = session(() => Promise.reject(new Error("status failed")));

    await expect(
      main(["--binary", "/bin/agent-track"], root, {
        fs,
        output: memoryOutput(),
        start: () => Promise.resolve(running),
      }),
    ).rejects.toThrow("status failed");
    expect(running.close).toHaveBeenCalledOnce();
  });
});
