import {
  chmodSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import {createServer, type Server} from "node:http";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {startAgentTrack} from "../../../src/adapters/agent-track-process.js";
import {startCamera} from "../../../src/adapters/camera-chromium.js";

const pngSignature = [0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
const isPng = (path: string): boolean =>
  pngSignature.every((byte, index) => readFileSync(path)[index] === byte);

let root: string;

beforeAll(() => {
  root = mkdtempSync(join(tmpdir(), "agent-track-screenshots-test-"));
});

afterAll(() => {
  rmSync(root, {recursive: true, force: true});
});

// A fake agent-track that prints what it was given and where it ran, and a
// server URL for serve, then waits until it is stopped.
describe("startAgentTrack", () => {
  it("runs status and serve on a copy of the bundle with a home of its own", async () => {
    const source = join(root, "saved-searches");
    mkdirSync(source);
    writeFileSync(join(source, "plan.md"), "# Plan\n");
    const binary = join(root, "agent-track");
    writeFileSync(
      binary,
      [
        "#!/bin/sh",
        'if [ "$1" = serve ]; then echo "http://127.0.0.1:4100/?token=secret"; exec sleep 30; fi',
        'echo "args: $*"',
        'echo "home: $HOME"',
        'test -f "$4/plan.md" && echo "bundle copied"',
      ].join("\n"),
    );
    chmodSync(binary, 0o755);
    const agentTrack = await startAgentTrack({
      binary,
      skills: "/skills",
      source,
      bundle: "plans/saved-searches",
      environment: {PATH: "/usr/bin:/bin"},
    });

    try {
      const status = await agentTrack.status();
      expect(status).toContain(
        "args: status --skills /skills plans/saved-searches",
      );
      expect(status).toMatch(/home: .*agent-track-screenshots-.*\/home/);
      expect(status).toContain("bundle copied");
      await expect(agentTrack.serve()).resolves.toBe(
        "http://127.0.0.1:4100/?token=secret",
      );
    } finally {
      await agentTrack.close();
    }
  });
});

// Chromium of the development shell photographs a page of a local server.
describe("startCamera", () => {
  let server: Server;
  let origin: string;

  beforeAll(async () => {
    server = createServer((_request, response) => {
      response.setHeader("content-type", "text/html");
      response.end(
        '<!doctype html><title>t</title><p data-ready>ready</p><footer class="hidden">read now</footer>',
      );
    });
    await new Promise<void>((resolve) => {
      server.listen(0, "127.0.0.1", resolve);
    });
    const address = server.address();
    if (address === null || typeof address === "string") {
      throw new Error("the server has no port");
    }
    origin = `http://127.0.0.1:${String(address.port)}`;
  });

  afterAll(async () => {
    await new Promise((resolve) => server.close(resolve));
  });

  it("writes a PNG image of an HTML element and of each page", async () => {
    const camera = await startCamera({
      viewport: {width: 320, height: 200},
      deviceScaleFactor: 1,
      timezone: "UTC",
      clock: "2026-11-28T12:00:00Z",
      ready: "[data-ready]",
      hidden: ".hidden",
    });
    try {
      await camera.photographHtml(
        '<div class="window">terminal</div>',
        ".window",
        join(root, "window.png"),
      );
      await camera.photographSite(origin + "/?token=secret", [
        {url: origin + "/", file: join(root, "page.png"), fullPage: false},
        {url: origin + "/flow/", file: join(root, "flow.png"), fullPage: true},
      ]);
    } finally {
      await camera.close();
    }

    expect(isPng(join(root, "window.png"))).toBe(true);
    expect(isPng(join(root, "page.png"))).toBe(true);
    expect(isPng(join(root, "flow.png"))).toBe(true);
  });
});
