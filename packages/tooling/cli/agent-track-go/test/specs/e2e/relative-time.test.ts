import {readFile, writeFile} from "node:fs/promises";
import {join} from "node:path";
import type {Locator} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  fixtures,
  harness,
  liveUpdates,
  visit,
  type Session,
} from "./support/viewer.js";

const minute = 60_000;
const hour = 60 * minute;

// The runs of order-refunds are of 2026-11-08 to 2026-11-15, so each one is
// days old on the clock of the server, which is the clock of the day.
const run = "2026-11-15T10:00:00Z";

const days = async (age: Locator): Promise<number> => {
  const words = await age.innerText();
  expect(words).toMatch(/^\d+ days ago$/);
  return Number.parseInt(words, 10);
};

describe("the instants of the workflow viewer", () => {
  const viewers = harness();
  let session: Session;
  let bundle: string;

  beforeAll(async () => {
    await viewers.start("agent-track-times-");
    bundle = await viewers.copy(join(fixtures, "order-refunds"));
    session = await viewers.open(bundle, "light", {timezone: "Asia/Kolkata"});
    // The clock of the page starts at the instant of the day and moves only
    // as fast as the spec moves it past that.
    await session.page.clock.install();
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("name their zone in the text and have the local time as the title", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/log/", "log");
    // The log names the zone of its times of day one time, above the days.
    const clock = page.locator(`time[data-time="clock"][datetime="${run}"]`);
    expect(await clock.innerText()).toBe("10:00");
    expect(await page.getByRole("main").innerText()).toContain(
      "The times of day are in UTC.",
    );
    expect(await clock.getAttribute("title")).toMatch(
      /^2026-11-15 15:30 UTC\+5:30 \(\d+ days ago\)$/,
    );
    const age = page
      .locator(`time[data-time="age"][datetime="${run}"]`)
      .first();
    expect(await age.getAttribute("title")).toBe("2026-11-15 15:30 UTC+5:30");
    await days(age);

    const read = page.locator('.page-footer time[data-time="clock"]');
    expect(await read.innerText()).toMatch(/^\d{4}-\d\d-\d\d \d\d:\d\d UTC$/);
    expect(await read.getAttribute("title")).toMatch(
      /^\d{4}-\d\d-\d\d \d\d:\d\d UTC\+5:30 \(less than a minute ago\)$/,
    );
  });

  it("keep their age correct in the words of the server", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/log/", "log");
    const read = page.locator('.page-footer time[data-time="age"]');
    const age = page
      .locator(`time[data-time="age"][datetime="${run}"]`)
      .first();
    expect(await read.innerText()).toBe("less than a minute ago");
    const before = await days(age);

    await page.clock.fastForward(minute);
    expect(await read.innerText()).toBe("1 minute ago");
    await page.clock.fastForward(minute);
    expect(await read.innerText()).toBe("2 minutes ago");
    await page.clock.fastForward(58 * minute);
    expect(await read.innerText()).toBe("1 hour ago");
    await page.clock.fastForward(23 * hour);
    expect(await read.innerText()).toBe("24 hours ago");
    expect(await days(age)).toBe(before + 1);
    await page.clock.fastForward(24 * hour);
    expect(await read.innerText()).toBe("2 days ago");
    expect(await days(age)).toBe(before + 2);
  });

  it("keep the number of a stat apart from its unit", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/", "overview");
    const stat = page.locator(`.stat time[data-time="age"][datetime="${run}"]`);
    const count = stat.locator("[data-time-count]");
    const unit = stat.locator("[data-time-unit]");
    expect(await stat.getAttribute("title")).toBe("2026-11-15 15:30 UTC+5:30");
    expect(await unit.innerText()).toBe("days ago");
    const before = Number.parseInt(await count.innerText(), 10);
    await page.clock.fastForward(24 * hour);
    expect(await count.innerText()).toBe(String(before + 1));
    expect(await unit.innerText()).toBe("days ago");
  });

  it("stay correct while the reader pauses the live updates", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/log/", "log");
    await page.getByRole("button", {name: liveUpdates}).click();
    const age = page
      .locator(`time[data-time="age"][datetime="${run}"]`)
      .first();
    const before = await days(age);
    await page.clock.fastForward(24 * hour);
    expect(await days(age)).toBe(before + 1);
    await page.getByRole("button", {name: liveUpdates}).click();
  });

  // The server reads the bundle on its own clock, which the spec did not
  // move, so the page takes the clock of the server again for this instant.
  it("keep the age of the banner of an out-of-date bundle correct", async () => {
    const {page, viewer} = session;
    await page.clock.setSystemTime(new Date());
    await visit(page, viewer.base + "/plan", "plan");
    const plan = join(bundle, "plan.md");
    const text = await readFile(plan, "utf8");
    await writeFile(plan, text.replace(/^title: .*\n/m, ""));
    const banner = page.locator("[data-out-of-date]");
    await banner.waitFor();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    const since = banner.locator('time[data-time="age"]');
    expect(await banner.locator('time[data-time="clock"]').innerText()).toMatch(
      / UTC$/,
    );
    expect(await since.innerText()).toBe("less than a minute ago");
    await page.clock.fastForward(5 * minute);
    expect(await since.innerText()).toBe("5 minutes ago");
    // Assistive technology would say a live region again at each minute.
    expect(
      await banner.evaluate((b) => b.closest("[role], [aria-live]")),
    ).toBeNull();
  });
});
