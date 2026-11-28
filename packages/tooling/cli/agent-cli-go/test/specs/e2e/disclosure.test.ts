import {readFile, writeFile} from "node:fs/promises";
import {join} from "node:path";
import type {Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  crawl,
  fixtures,
  harness,
  mark,
  marked,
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

  it("have an id of their own on every page", crawl, async () => {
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

// The list of links of the flow page is the main view of a window below
// 640px. The server renders it open for every window.
describe("a disclosure that is the main view of a narrow window", () => {
  const viewers = harness();
  let session: Session;
  let copy: string;
  const flow = "/flow/";
  const list = "#flow-links";
  const phone = {width: 390, height: 844};
  const wide = {width: 1280, height: 720};
  const choice = `agent-cli-workflow-disclosures:${flow}`;

  /** Opens the flow page in a window of the size, with the choices. */
  const open = async (
    size: {width: number; height: number},
    choices?: Record<string, boolean>,
  ): Promise<Page> => {
    const {page, viewer} = session;
    await page.setViewportSize(size);
    await page.evaluate(
      ([key, text]) => {
        sessionStorage.clear();
        if (key && text) sessionStorage.setItem(key, text);
      },
      [choice, choices && JSON.stringify(choices)],
    );
    await visit(page, viewer.base + flow, "flow");
    await settled(page);
    return page;
  };

  beforeAll(async () => {
    await viewers.start("agent-cli-narrow-disclosure-");
    copy = await viewers.copy(bundle);
    session = await viewers.open(copy, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("starts open in a narrow window and closed in a wide one, and keeps no choice for that", async () => {
    const narrow = await open(phone);
    expect(await isOpen(narrow, list)).toBe(true);
    expect(await stored(narrow)).toEqual({});
    const broad = await open(wide);
    expect(await isOpen(broad, list)).toBe(false);
    expect(await stored(broad)).toEqual({});
    // The controls of the view have no mark, and start as the server
    // renders them at both widths.
    expect(await isOpen(broad, "#flow-view")).toBe(false);
  });

  it("follows the choice of the reader in a window of each width", async () => {
    const narrow = await open(phone, {"flow-links": false});
    expect(await isOpen(narrow, list)).toBe(false);
    const broad = await open(wide, {"flow-links": true});
    expect(await isOpen(broad, list)).toBe(true);

    // The reader makes the choice with the summary, and it lasts.
    const page = await open(wide);
    await page.locator(`${list} > summary`).click();
    await settled(page);
    expect(await isOpen(page, list)).toBe(true);
    expect(await stored(page)).toEqual({[choice]: '{"flow-links":true}'});
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, list)).toBe(true);
    await page.locator(`${list} > summary`).click();
    await settled(page);
    expect(await stored(page)).toEqual({[choice]: '{"flow-links":false}'});
    await page.setViewportSize(phone);
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, list)).toBe(false);
  });

  /**
   * Shows another view of the page, takes an update of the bundle, gives the
   * window the other size and goes back to the first view. The page stays
   * the same document.
   */
  const move = async (
    page: Page,
    other: {width: number; height: number},
    title: {from: string; to: string},
  ): Promise<void> => {
    await mark(page);
    await page.getByRole("link", {name: "Fold Work", exact: true}).click();
    await page.getByRole("link", {name: "Unfold Work"}).waitFor();
    const help = join(copy, "work", "points-help-w3ms.md");
    await writeFile(
      help,
      (await readFile(help, "utf8")).replace(
        `title: ${title.from}`,
        `title: ${title.to}`,
      ),
    );
    await page.locator(list).getByText(title.to).first().waitFor({
      state: "attached",
    });
    await page.setViewportSize(other);
    await page.goBack();
    await page.getByRole("link", {name: "Fold Work", exact: true}).waitFor();
    expect(await marked(page)).toBe(true);
  };

  it("stays closed in a wide window through another view, an update and a narrower window", async () => {
    const page = await open(wide);
    await move(page, phone, {from: "Points help page", to: "Points help text"});
    expect(await isOpen(page, list)).toBe(false);
    expect(await stored(page)).toEqual({});
  });

  it("stays open in a narrow window through another view, an update and a wider window", async () => {
    const page = await open(phone);
    await move(page, wide, {from: "Points help text", to: "Points help page"});
    expect(await isOpen(page, list)).toBe(true);
    expect(await stored(page)).toEqual({});
  });

  it("is closed in a wide window before the first paint", async () => {
    const page = await open(wide);
    const delay = 400;
    await page.route("**/js/dom/disclosure.js", async (route) => {
      await new Promise((done) => setTimeout(done, delay));
      await route.continue();
    });
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    await page.unroute("**/js/dom/disclosure.js");
    await page.waitForFunction(
      () => performance.getEntriesByName("first-paint").length > 0,
    );
    const timing = await page.evaluate(() => {
      const [paint] = performance.getEntriesByName("first-paint");
      const module = performance
        .getEntriesByType("resource")
        .find((entry) => entry.name.endsWith("/js/dom/disclosure.js"));
      return {
        paint: paint?.startTime ?? 0,
        module: module
          ? module.startTime + module.duration
          : Number.POSITIVE_INFINITY,
      };
    });
    // The module holds the first paint back, so the reader never sees the
    // list open.
    expect(timing.module).toBeGreaterThanOrEqual(delay);
    expect(timing.paint).toBeGreaterThanOrEqual(timing.module);
    expect(await isOpen(page, list)).toBe(false);
  });

  it("is open at every width on a page without its scripts", async () => {
    const {page, viewer, close} = await viewers.open(copy, "light", {
      javaScript: false,
    });
    for (const size of [phone, wide]) {
      await page.setViewportSize(size);
      await page.goto(viewer.base + flow);
      expect(
        await page.locator(list).getAttribute("open"),
        String(size.width),
      ).not.toBeNull();
    }
    await close();
  });
});
