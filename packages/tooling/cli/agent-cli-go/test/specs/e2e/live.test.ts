import {appendFile} from "node:fs/promises";
import {join} from "node:path";
import type {Page, Request} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {fixtures, harness, visit, type Session} from "./support/viewer.js";

const isEvents = (request: Request): boolean =>
  new URL(request.url()).pathname === "/_/events";

const version = (page: Page): Promise<string | undefined> =>
  page.evaluate(() => document.documentElement.dataset.version);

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

  it("show a change of the bundle at once", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    const shown = await version(page);
    const text = await change();
    await page.getByText(text).waitFor();
    expect(await version(page)).not.toBe(shown);
  });

  it("hold a change back while the reader pauses and show it on request", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    const pause = page.getByRole("button", {name: "Pause live updates"});
    const status = page.locator("[data-live-status]");
    const offer = page.getByRole("button", {name: "Show the change"});
    await pause.click();
    expect(await pause.getAttribute("aria-pressed")).toBe("true");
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
    await page.locator("[data-live]:not([hidden])").waitFor();
    // The pause lasts for the browser tab, so the new page keeps it.
    expect(await pause.getAttribute("aria-pressed")).toBe("true");
    expect(await status.innerText()).toBe("Live updates are paused.");
    await pause.click();
    expect(await pause.getAttribute("aria-pressed")).toBe("false");
    expect(await status.innerText()).toBe("");
  });

  it("show the pending change when the reader resumes", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    const pause = page.getByRole("button", {name: "Pause live updates"});
    await pause.click();
    const text = await change();
    await page.getByRole("button", {name: "Show the change"}).waitFor();
    await pause.click();
    await page.getByText(text).waitFor();
    await page.locator("[data-live]:not([hidden])").waitFor();
    expect(await pause.getAttribute("aria-pressed")).toBe("false");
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
    const pause = page.getByRole("button", {name: "Pause live updates"});
    expect(await pause.getAttribute("aria-pressed")).toBe("true");

    const text = await change();
    await page.getByRole("button", {name: "Show the change"}).waitFor();
    expect(await page.getByText(text).count()).toBe(0);
    await pause.click();
    await page.getByText(text).waitFor();
  });
});
