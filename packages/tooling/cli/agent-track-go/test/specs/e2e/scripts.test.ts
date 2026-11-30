import {join} from "node:path";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  crawl,
  fixtures,
  harness,
  pages,
  visit,
  type Session,
} from "./support/viewer.js";

// loyalty-points has a work package, an accepted criterion, a log and a
// flow with a folded package, so it holds every kind of page.
const bundle = join(fixtures, "loyalty-points");

describe("the scripts of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;

  beforeAll(async () => {
    await viewers.start("agent-track-scripts-");
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it(
    "run on every page without an error or a refusal of the policy",
    crawl,
    async () => {
      const {page, viewer} = session;
      const faults: string[] = [];
      page.on("pageerror", (error) => {
        faults.push(error.message);
      });
      page.on("console", (message) => {
        if (message.type() === "error") faults.push(message.text());
      });
      const all = await pages(page, viewer.base);
      expect(all.length).toBeGreaterThan(15);
      expect(faults).toEqual([]);
    },
  );

  it("load as modules of one digest that the browser may keep", async () => {
    const {page, viewer} = session;
    const scripts = new Map<string, string>();
    // A page of another context has no script in its cache.
    const context = await viewers.browser().newContext();
    await context.addCookies(await page.context().cookies());
    const fresh = await context.newPage();
    fresh.on("response", (response) => {
      const {pathname} = new URL(response.url());
      if (pathname.endsWith(".js")) {
        scripts.set(
          pathname,
          `${String(response.status())} ${response.headers()["cache-control"] ?? ""}`,
        );
      }
    });
    await visit(fresh, viewer.base + "/", "overview");
    await context.close();
    const names = [...scripts.keys()].toSorted();
    const digest = /^\/_\/assets\/([0-9a-f]{16})\//.exec(names[0] ?? "")?.[1];
    expect(digest).toBeDefined();
    const root = `/_/assets/${String(digest)}`;
    expect(names).toEqual([
      `${root}/chrome.js`,
      `${root}/js/core/disclosure.js`,
      `${root}/js/core/filter.js`,
      `${root}/js/core/live.js`,
      `${root}/js/core/morph.js`,
      `${root}/js/core/neighbors.js`,
      `${root}/js/core/outline.js`,
      `${root}/js/core/owned.js`,
      `${root}/js/core/relative-time.js`,
      `${root}/js/core/update.js`,
      `${root}/js/dom/change-mark.js`,
      `${root}/js/dom/disclosure.js`,
      `${root}/js/dom/filter.js`,
      `${root}/js/dom/header-height.js`,
      `${root}/js/dom/keep-place.js`,
      `${root}/js/dom/live.js`,
      `${root}/js/dom/morph.js`,
      `${root}/js/dom/nav-popover.js`,
      `${root}/js/dom/neighbors.js`,
      `${root}/js/dom/outline.js`,
      `${root}/js/dom/owned.js`,
      `${root}/js/dom/print.js`,
      `${root}/js/dom/relative-time.js`,
      `${root}/js/dom/side-column.js`,
      `${root}/js/dom/twin.js`,
      `${root}/js/dom/update.js`,
      `${root}/js/main.js`,
    ]);
    expect(new Set(scripts.values())).toEqual(
      new Set(["200 private, max-age=31536000, immutable"]),
    );
  });

  it("leave the page whole without them", async () => {
    const still = await viewers.open(bundle, "light", {javaScript: false});
    const {page, viewer} = still;
    const response = await page.goto(viewer.base + "/log/");
    expect(response?.status()).toBe(200);
    expect(await page.locator("[data-live]").isHidden()).toBe(true);
    expect(await page.locator("[data-live-pause]").isHidden()).toBe(true);
    expect(await page.locator("time[data-time]").count()).toBeGreaterThan(3);
    const day = page.locator("details.record-group").nth(1);
    expect(await day.getAttribute("open")).toBeNull();
    await day.locator("summary").click();
    expect(await day.getAttribute("open")).not.toBeNull();
    await still.close();
  });
});
