import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {describe, expect, it} from "vitest";
import {capture} from "../../../src/capture.js";
import {boldFontFile, regularFontFile, tokensFile} from "../../../src/plan.js";
import type {AgentTrack, Camera, SiteShot} from "../../../src/ports.js";

const root = "/repository";
const images = root + "/packages/asset/asset-images";

const recording = () => {
  const calls: string[] = [];
  const pages: {html: string; selector: string; file: string}[] = [];
  const sites: {entry: string; shots: readonly SiteShot[]}[] = [];
  const agentTrack: AgentTrack = {
    status: () => {
      calls.push("status");
      return Promise.resolve("plans/saved-searches: Saved searches\n");
    },
    serve: () => {
      calls.push("serve");
      return Promise.resolve("http://127.0.0.1:4100/?token=secret");
    },
  };
  const camera: Camera = {
    photographHtml: (html, selector, file) => {
      calls.push("html");
      pages.push({html, selector, file});
      return Promise.resolve();
    },
    photographSite: (entry, shots) => {
      calls.push("site");
      sites.push({entry, shots});
      return Promise.resolve();
    },
  };
  return {calls, pages, sites, agentTrack, camera};
};

const fs = memoryFileSystem({
  files: {
    [`${root}/${tokensFile}`]: ":root { --canvas: #ffffff; }",
    [`${root}/${regularFontFile}`]: "regular",
    [`${root}/${boldFontFile}`]: "bold",
  },
});

describe("capture", () => {
  it("photographs the status output in a terminal window first", async () => {
    const record = recording();

    await capture(root, {fs, ...record});

    expect(record.calls).toEqual(["status", "html", "serve", "site"]);
    const [status] = record.pages;
    expect(status?.selector).toBe(".window");
    expect(status?.file).toBe(images + "/agent-track-status.png");
    expect(status?.html).toContain("agent-track status plans/saved-searches");
    expect(status?.html).toContain("plans/saved-searches: Saved searches");
    expect(status?.html).toContain(":root { --canvas: #ffffff; }");
  });

  it("photographs the overview, work and flow pages of the server", async () => {
    const record = recording();

    await capture(root, {fs, ...record});

    expect(record.sites).toEqual([
      {
        entry: "http://127.0.0.1:4100/?token=secret",
        shots: [
          {
            url: "http://127.0.0.1:4100/",
            file: images + "/agent-track-overview.png",
            fullPage: false,
          },
          {
            url: "http://127.0.0.1:4100/work/",
            file: images + "/agent-track-work.png",
            fullPage: false,
          },
          {
            url: "http://127.0.0.1:4100/flow/",
            file: images + "/agent-track-flow.png",
            fullPage: true,
          },
        ],
      },
    ]);
  });

  it("returns the images it wrote, relative to the root", async () => {
    const files = await capture(root, {fs, ...recording()});

    expect(files).toEqual([
      "packages/asset/asset-images/agent-track-status.png",
      "packages/asset/asset-images/agent-track-overview.png",
      "packages/asset/asset-images/agent-track-work.png",
      "packages/asset/asset-images/agent-track-flow.png",
    ]);
  });
});
