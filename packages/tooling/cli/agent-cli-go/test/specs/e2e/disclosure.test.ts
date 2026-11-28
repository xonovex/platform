import {join} from "node:path";
import type {Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  fixtures,
  harness,
  pages,
  visit,
  type Session,
} from "./support/viewer.js";

// loyalty-points has a work item with a criterion that the server opens, and
// a log of several days, of which the server opens the newest.
const bundle = join(fixtures, "loyalty-points");
const item = "/work/points-api-r2xk";

const isOpen = (page: Page, selector: string): Promise<boolean> =>
  page.locator(selector).evaluate((details) => details.hasAttribute("open"));

/** The choices that the browser tab keeps, by the path of their page. */
const stored = (page: Page): Promise<Record<string, string>> =>
  page.evaluate(() =>
    Object.fromEntries(
      Object.entries(sessionStorage).filter(([key]) =>
        key.startsWith("agent-cli-workflow-disclosures:"),
      ),
    ),
  );

/** Waits until the browser has sent the toggle events that it queued. */
const settled = (page: Page): Promise<void> =>
  page.evaluate(
    () =>
      new Promise<void>((done) => {
        requestAnimationFrame(() => setTimeout(done, 0));
      }),
  );

describe("the disclosures of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;

  beforeAll(async () => {
    await viewers.start("agent-cli-disclosure-");
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("have an id of their own on every page", async () => {
    const {page, viewer} = session;
    for (const path of await pages(page, viewer.base)) {
      await visit(page, viewer.base + path, path);
      const ids = await page.$$eval("details", (all) => all.map((d) => d.id));
      const every = await page.$$eval("[id]", (all) => all.map((e) => e.id));
      expect(ids, path).not.toContain("");
      // No other element of the page has the id of a disclosure.
      expect(
        ids.filter((id) => every.filter((other) => other === id).length !== 1),
        path,
      ).toEqual([]);
    }
  });

  it("keep no choice for a page that the reader only opened", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + item, "item");
    expect(await page.locator("details[open][id]").count()).toBeGreaterThan(0);
    await settled(page);
    expect(await stored(page)).toEqual({});
  });

  it("stay open after a reload, on the page of the choice only", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + item, "item");
    expect(await isOpen(page, "#details")).toBe(false);
    await page.locator("#details > summary").click();
    await settled(page);
    expect(await stored(page)).toEqual({
      [`agent-cli-workflow-disclosures:${item}`]: '{"details":true}',
    });

    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, "#details")).toBe(true);

    await visit(page, viewer.base + "/work/points-email-t6jw", "other");
    expect(await isOpen(page, "#details")).toBe(false);
  });

  it("stay closed after a reload when the reader closed one that the server opens", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + "/log/", "log");
    const days = await page.$$eval("details.record-group", (all) =>
      all.map((d) => ({id: d.id, open: d.hasAttribute("open")})),
    );
    const [newest, older] = days;
    expect(newest?.open).toBe(true);
    expect(older?.open).toBe(false);
    const first = `#${String(newest?.id)}`;
    const second = `#${String(older?.id)}`;

    await page.locator(`${first} > summary`).click();
    await page.locator(`${second} > summary`).click();
    await settled(page);
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, first)).toBe(false);
    expect(await isOpen(page, second)).toBe(true);

    // The reader opens it again, and that choice lasts as well.
    await page.locator(`${first} > summary`).click();
    await settled(page);
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, first)).toBe(true);
  });

  it("are restored before the first paint", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + item, "item");
    await page.locator("#details > summary").click();
    await settled(page);
    // A module that arrives late holds the first paint back, so the reader
    // never sees the disclosure in the state before the restore.
    const delay = 400;
    await page.route("**/js/dom/disclosure.js", async (route) => {
      await new Promise((done) => setTimeout(done, delay));
      await route.continue();
    });
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    await page.unroute("**/js/dom/disclosure.js");
    const timing = await page.evaluate(() => {
      const [paint] = performance.getEntriesByName("first-paint");
      const module = performance
        .getEntriesByType("resource")
        .find((entry) => entry.name.endsWith("/js/dom/disclosure.js"));
      return {
        paint: paint?.startTime ?? 0,
        // The duration of a resource ends with the last byte of its response.
        module: module
          ? module.startTime + module.duration
          : Number.POSITIVE_INFINITY,
      };
    });
    expect(timing.module).toBeGreaterThanOrEqual(delay);
    expect(timing.paint).toBeGreaterThanOrEqual(timing.module);
    expect(await isOpen(page, "#details")).toBe(true);
  });
});
