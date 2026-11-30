import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  fixtures,
  harness,
  mark,
  marked,
  visit,
  type Session,
} from "./support/viewer.js";

/** The path, the query and the fragment of the address of the page. */
const address = (page: Page): string => {
  const url = new URL(page.url());
  return url.pathname + url.search + url.hash;
};

/** The accessible name that the focused element has from its label. */
const focusedLabel = (page: Page): Promise<string | null | undefined> =>
  page.evaluate(() => document.activeElement?.getAttribute("aria-label"));

const scrolled = (page: Page): Promise<number> =>
  page.evaluate(() => Math.round(scrollY));

/**
 * A link of a disclosure of the flow page, shown: the controls of the view
 * start closed, and with script the browser tab keeps a disclosure as the
 * reader left it.
 */
const linkIn = async (
  page: Page,
  disclosure: string,
  name: string,
): Promise<Locator> => {
  const group = page.getByRole("group").filter({hasText: disclosure});
  if ((await group.getAttribute("open")) === null) {
    await group.locator("> summary").click();
  }
  return group.getByRole("link", {name});
};

const view = "Change the view";
const documents = "Documents and links in this view";
const shownResearch = "Research: shown. Hide Research.";
const hiddenResearch = "Research: hidden. Show Research.";

const hideResearch =
  "/flow/?phases=critiques&phases=decisions&phases=implementation&phases=plan&phases=verdicts&phases=work#flow-controls";
const foldWork = "/flow/?closed=work:none#flow-work:none";

describe("a link to another view of the flow of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;
  let bundle: string;

  beforeAll(async () => {
    await viewers.start("agent-track-keep-place-");
    bundle = await viewers.copy(join(fixtures, "order-refunds"));
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("shows the view in the page that the reader has, with the focus on the link", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/flow/", "flow");
    await mark(page);
    const research = page.getByRole("heading", {name: "Research", exact: true});
    const shown = await page.locator("[data-box]").count();
    const hide = await linkIn(page, view, shownResearch);
    await hide.scrollIntoViewIfNeeded();
    const before = await scrolled(page);
    await hide.click();
    await page.getByRole("link", {name: hiddenResearch}).waitFor();

    expect(await marked(page)).toBe(true);
    expect(address(page)).toBe(hideResearch);
    expect(await page.locator("[data-box]").count()).toBeLessThan(shown);
    expect(await research.count()).toBe(0);
    // The link that the reader used is the link of the new view.
    expect(await focusedLabel(page)).toBe(hiddenResearch);
    expect(await scrolled(page)).toBe(before);
    // An update of another view announces no rows.
    expect(await page.getByRole("status").innerText()).toBe("");
  });

  it("goes back and forward through the views", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/flow/", "flow");
    await mark(page);
    const fold = page.getByRole("link", {name: "Fold Work", exact: true});
    const boxes = page.locator("[data-box]");
    const shown = await boxes.count();
    await fold.click();
    await expect.poll(() => address(page)).toBe(foldWork);
    await expect.poll(() => boxes.count()).toBeLessThan(shown);
    const folded = await boxes.count();

    await (await linkIn(page, view, shownResearch)).click();
    await expect.poll(() => boxes.count()).toBeLessThan(folded);
    const both = address(page);
    expect(both).toContain("closed=work:none");
    expect(both).toContain("phases=");

    await page.goBack();
    await expect.poll(() => boxes.count()).toBe(folded);
    expect(address(page)).toBe(foldWork);
    await page.goBack();
    await expect.poll(() => boxes.count()).toBe(shown);
    expect(address(page)).toBe("/flow/");
    await page.goForward();
    await expect.poll(() => boxes.count()).toBe(folded);
    expect(address(page)).toBe(foldWork);
    await page.goForward();
    await expect.poll(() => boxes.count()).toBeLessThan(folded);
    expect(address(page)).toBe(both);
    expect(await marked(page)).toBe(true);
  });

  it("moves the focus to the box that the view names when the link is gone", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/flow/", "flow");
    await mark(page);
    const focus = await linkIn(page, documents, "Focus on Refund report");
    await focus.focus();
    await page.keyboard.press("Enter");
    await expect
      .poll(() => address(page))
      .toBe(
        "/flow/?focus=work/refund-report-x4dn#flow-work/refund-report-x4dn",
      );
    expect(await marked(page)).toBe(true);
    const box = page.locator('[id="flow-work/refund-report-x4dn"]');
    await expect
      .poll(() => box.evaluate((node) => document.activeElement === node))
      .toBe(true);
    // The box is in the window, and its link leads to the page of the
    // document, which the browser loads.
    const place = await box.boundingBox();
    expect(place?.y).toBeGreaterThanOrEqual(0);
    expect((place?.y ?? 0) + (place?.height ?? 0)).toBeLessThanOrEqual(720);
    await page.keyboard.press("Enter");
    await page.waitForURL(viewer.base + "/work/refund-report-x4dn");
    expect(await marked(page)).toBe(false);
  });

  it("leaves a click with a modifier key to the browser", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/flow/", "flow");
    await mark(page);
    const hide = await linkIn(page, view, shownResearch);
    const opened = page.context().waitForEvent("page");
    await hide.click({modifiers: ["ControlOrMeta"]});
    const tab = await opened;
    // A new tab starts on an empty page, which is loaded at once.
    await tab.waitForURL((url) => url.origin === viewer.base);
    expect(address(tab)).toBe(hideResearch);
    await tab.close();
    expect(address(page)).toBe("/flow/");
    expect(await marked(page)).toBe(true);
  });

  it("loads the page of the view when the server does not answer with it", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/flow/", "flow");
    await mark(page);
    await page.route(
      (url) => url.pathname === "/flow/",
      (route) =>
        route.request().resourceType() === "fetch"
          ? route.fulfill({status: 500, contentType: "text/html", body: "no"})
          : route.continue(),
    );
    await (await linkIn(page, view, shownResearch)).click();
    await page.getByRole("link", {name: hiddenResearch}).waitFor();
    expect(address(page)).toBe(hideResearch);
    expect(await marked(page)).toBe(false);
    await page.unrouteAll();
  });

  it("loads the page of the view without script", async () => {
    const still = await viewers.open(bundle, "light", {javaScript: false});
    const {page, viewer} = still;
    await page.goto(viewer.base + "/flow/");
    const hide = await linkIn(page, view, shownResearch);
    const load = page.waitForEvent("load");
    await hide.click();
    await load;
    expect(address(page)).toBe(hideResearch);
    await (await linkIn(page, view, hiddenResearch)).waitFor();
    await still.close();
  });
});
