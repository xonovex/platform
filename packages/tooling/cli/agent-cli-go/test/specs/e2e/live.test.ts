import {appendFile} from "node:fs/promises";
import {join} from "node:path";
import type {Page, Request} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  audit,
  fixtures,
  harness,
  liveUpdates,
  mark,
  marked,
  visit,
  type Session,
} from "./support/viewer.js";

const isEvents = (request: Request): boolean =>
  new URL(request.url()).pathname === "/_/events";

const version = (page: Page): Promise<string | undefined> =>
  page.evaluate(() => document.documentElement.dataset.version);

// A write to the bundle can also bring in the notice of a run in progress,
// which the status line then says after the rows.
const run = String.raw`( A run is writing to this bundle now\.)?`;
const oneRow = new RegExp(
  String.raw`^Updated \d\d:\d\d\. 1 row changed\.${run}$`,
);
const oneRowPaused = new RegExp(
  String.raw`^Updated \d\d:\d\d\. 1 row changed\.${run} Live updates are paused\.$`,
);
const nothingPaused = new RegExp(
  String.raw`^Updated \d\d:\d\d\.( Nothing on this page changed\.|${run}) Live updates are paused\.$`,
);

describe("the live updates of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;
  let bundle: string;
  let paragraphs = 0;

  /** Writes a paragraph to the plan and returns it. */
  const change = async (): Promise<string> => {
    paragraphs += 1;
    const text = `A paragraph that arrives live, number ${String(paragraphs)}.`;
    await appendFile(join(bundle, "plan.md"), `\n${text}\n`);
    return text;
  };

  beforeAll(async () => {
    await viewers.start("agent-cli-live-");
    bundle = await viewers.copy(join(fixtures, "order-refunds"));
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("listen at the URL that the page names for its version", async () => {
    const {page, viewer} = session;
    const opened = page.waitForRequest(isEvents);
    await visit(page, viewer.base + "/plan", "plan");
    const stream = await opened;
    const request = new URL(stream.url());
    const named = await page
      .locator("[data-live]")
      .getAttribute("data-live-events");
    expect(request.pathname + request.search).toBe(named);
    expect(named).toBe(`/_/events?since=${String(await version(page))}`);
  });

  it("show a change of the bundle at once in the page that the reader has", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    const status = page.getByRole("status");
    expect(await status.innerText()).toBe("");
    const shown = await version(page);

    const text = await change();
    await page.getByText(text).waitFor();
    expect(await marked(page)).toBe(true);
    // The version follows, and with it the URL of the events of the page.
    const now = await version(page);
    expect(now).not.toBe(shown);
    expect(
      await page.locator("[data-live]").getAttribute("data-live-events"),
    ).toBe(`/_/events?since=${String(now)}`);
    expect(await status.innerText()).toMatch(oneRow);

    // The stream of the page tells of the next change too.
    const next = await change();
    await page.getByText(next).waitFor();
    expect(await marked(page)).toBe(true);
    expect(await status.innerText()).toMatch(oneRow);
  });

  it("hold a change back while the reader pauses and show it on request", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    const pause = page.getByRole("button", {name: liveUpdates});
    const status = page.getByRole("status");
    const offer = page.getByRole("button", {name: "Show the change"});
    expect(await pause.innerText()).toBe("Pause live updates");
    expect(await pause.locator(".live__bars").isVisible()).toBe(true);
    expect(await pause.locator(".live__play").isVisible()).toBe(false);
    await pause.click();
    // The button names the action that it performs and has no pressed state.
    expect(await pause.innerText()).toBe("Resume live updates");
    expect(await pause.locator(".live__play").isVisible()).toBe(true);
    expect(await pause.locator(".live__bars").isVisible()).toBe(false);
    expect(await pause.getAttribute("aria-pressed")).toBeNull();
    expect(await status.innerText()).toBe("Live updates are paused.");
    expect(await offer.isHidden()).toBe(true);
    const shown = await version(page);

    const text = await change();
    await offer.waitFor();
    expect(await status.innerText()).toBe("The bundle changed.");
    expect(await version(page)).toBe(shown);
    expect(await page.getByText(text).count()).toBe(0);

    await offer.click();
    await page.getByText(text).waitFor();
    expect(await marked(page)).toBe(true);
    // The pause stays, and the offer goes with the change that it showed.
    expect(await pause.innerText()).toBe("Resume live updates");
    expect(await offer.isHidden()).toBe(true);
    expect(await status.innerText()).toMatch(oneRowPaused);
    await pause.click();
    expect(await pause.innerText()).toBe("Pause live updates");
    expect(await status.innerText()).toMatch(oneRow);
  });

  it("keep the navigation that stays below the header clear of the status row", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    const pause = page.getByRole("button", {name: liveUpdates});
    const pages = page
      .getByRole("navigation", {name: "Pages of this change"})
      .filter({visible: true});
    const stays = async (): Promise<number | undefined> =>
      (await pages.boundingBox())?.y;
    await page.evaluate(() => {
      scrollBy(0, 600);
    });
    const before = await stays();
    expect(await page.getByRole("status").innerText()).toBe("");

    await pause.click();
    const row = await page.locator("[data-live]").boundingBox();
    expect(row?.height).toBe(41);
    await expect.poll(stays).toBe((before ?? 0) + 41);
    await pause.click();
    await expect.poll(stays).toBe(before);
  });

  it("show the pending change when the reader resumes", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    const pause = page.getByRole("button", {name: liveUpdates});
    await pause.click();
    const text = await change();
    await page.getByRole("button", {name: "Show the change"}).waitFor();
    await pause.click();
    await page.getByText(text).waitFor();
    expect(await marked(page)).toBe(true);
    expect(await pause.innerText()).toBe("Pause live updates");
  });

  it("answer the reader who asks for a change that is on another page", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const pause = page.getByRole("button", {name: liveUpdates});
    const offer = page.getByRole("button", {name: "Show the change"});
    await pause.click();
    const shown = await version(page);
    await change();
    await offer.click();
    await expect.poll(() => version(page)).not.toBe(shown);
    expect(await page.getByRole("status").innerText()).toMatch(nothingPaused);
    await pause.click();
  });

  // Playwright starts Chromium without the back/forward cache, so the spec
  // sends the events that the cache sends to a page.
  it("close the stream when the page hides and open it when the page comes back", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    const opened: string[] = [];
    page.on("request", (request) => {
      if (isEvents(request)) opened.push(request.url());
    });

    const closed = page.waitForEvent("requestfailed", isEvents);
    await page.evaluate(() =>
      globalThis.dispatchEvent(
        new PageTransitionEvent("pagehide", {persisted: true}),
      ),
    );
    const aborted = await closed;
    expect(aborted.failure()?.errorText).toBe("net::ERR_ABORTED");

    // Another page of the tab paused the updates in the meantime.
    await page.evaluate(() => {
      sessionStorage.setItem("agent-cli-workflow-paused", "true");
      globalThis.dispatchEvent(
        new PageTransitionEvent("pageshow", {persisted: false}),
      );
    });
    const reopened = page.waitForRequest(isEvents);
    await page.evaluate(() =>
      globalThis.dispatchEvent(
        new PageTransitionEvent("pageshow", {persisted: true}),
      ),
    );
    await reopened;
    expect(opened).toEqual([
      `${viewer.base}/_/events?since=${String(await version(page))}`,
    ]);
    const pause = page.getByRole("button", {name: liveUpdates});
    expect(await pause.innerText()).toBe("Resume live updates");

    const text = await change();
    await page.getByRole("button", {name: "Show the change"}).waitFor();
    expect(await page.getByText(text).count()).toBe(0);
    await pause.click();
    await page.getByText(text).waitFor();
  });

  describe.each(["light", "dark"] as const)(
    "on a screen of 390 pixels with a change that waits, %s",
    (scheme) => {
      let narrow: Session;

      beforeAll(async () => {
        narrow = await viewers.open(bundle, scheme);
        await narrow.page.setViewportSize({width: 390, height: 844});
      });
      afterAll(async () => {
        await narrow.close();
      });

      it("keep the header to one row and offer the change in a row below it", async () => {
        const {page, viewer} = narrow;
        await visit(page, viewer.base + "/plan", "plan");
        const pause = page.getByRole("button", {name: liveUpdates});
        const offer = page.getByRole("button", {name: "Show the change"});
        const header = page.getByRole("banner");
        const brand = header.getByRole("link", {name: "Order refunds"});
        const before = await header.boundingBox();

        await pause.click();
        const paused = await header.boundingBox();
        const text = await change();
        await offer.waitFor();

        // The name of the change, the pause button and the mode switch
        // share the one row of the header.
        const row = await brand.boundingBox();
        const tools = [
          await pause.boundingBox(),
          await header.getByRole("button", {name: "Dark mode"}).boundingBox(),
        ];
        for (const tool of tools) {
          expect(tool?.height).toBe(44);
          expect(
            row && tool && Math.abs(row.y + row.height / 2 - (tool.y + 22)),
          ).toBeLessThan(4);
        }
        // The pause button shows the play icon in place of the pause icon.
        expect(await pause.locator(".live__play").isVisible()).toBe(true);
        expect(await pause.locator(".live__bars").isVisible()).toBe(false);

        // The status line and the offer stand in one row below that row,
        // and the change that came in did not make the header taller.
        const status = await page.getByRole("status").boundingBox();
        const button = await offer.boundingBox();
        const pending = await header.boundingBox();
        expect(await page.getByRole("status").innerText()).toBe(
          "The bundle changed.",
        );
        expect(status?.y).toBeGreaterThanOrEqual((tools[0]?.y ?? 0) + 44);
        expect(
          status &&
            button &&
            Math.abs(
              status.y + status.height / 2 - (button.y + button.height / 2),
            ),
        ).toBeLessThan(4);
        expect(button?.height).toBeGreaterThanOrEqual(24);
        expect(pending?.height).toBe(paused?.height);
        expect((pending?.height ?? 0) - (before?.height ?? 0)).toBe(41);
        expect(
          await page.evaluate(
            () =>
              document.documentElement.scrollWidth -
              document.documentElement.clientWidth,
          ),
        ).toBe(0);
        await audit(page, `a change that waits at 390px, ${scheme}`);

        await offer.click();
        await page.getByText(text).waitFor();
        expect(await offer.isHidden()).toBe(true);
        await pause.click();
      });

      it("keep what a link brings into view clear of a status line of more than one row", async () => {
        const {page, viewer} = narrow;
        await visit(page, viewer.base + "/plan", "plan");
        const pause = page.getByRole("button", {name: liveUpdates});
        const header = page.getByRole("banner");
        const row = page.locator("[data-live]");
        const height = async (): Promise<number> =>
          (await row.boundingBox())?.height ?? 0;
        const heading = page.getByRole("heading", {name: "Scope"});
        /** The room that the heading keeps free above it in the window. */
        const room = (): Promise<number> =>
          heading.evaluate((node) =>
            Number.parseFloat(getComputedStyle(node).scrollMarginTop),
          );
        // The room is the height of the header, with the status row when
        // it shows, and a line of room below it.
        const line = 16;
        const short = (await header.boundingBox())?.height ?? 0;
        const apart = async (rows: number): Promise<number> =>
          Math.abs((await room()) - (short + rows + line));
        await expect.poll(() => apart(0)).toBeLessThan(0.5);

        await pause.click();
        expect(await height()).toBe(41);
        await expect.poll(() => apart(41)).toBeLessThan(0.5);

        // The line of a change that the reader asked for is longer than
        // the screen is wide.
        const text = await change();
        await page.getByRole("button", {name: "Show the change"}).click();
        await page.getByText(text).waitFor();
        expect(await page.getByRole("status").innerText()).toMatch(
          oneRowPaused,
        );
        const tall = await height();
        expect(tall).toBeGreaterThan(41);
        await expect.poll(() => apart(tall)).toBeLessThan(0.5);

        await heading.evaluate((node) => {
          location.hash = node.id;
        });
        const bar = await header.boundingBox();
        const place = await heading.boundingBox();
        const clear = (place?.y ?? 0) - ((bar?.y ?? 0) + (bar?.height ?? 0));
        expect(clear).toBeGreaterThanOrEqual(line - 1);
        expect(clear).toBeLessThan(80);
        await pause.click();
      });
    },
  );
});
