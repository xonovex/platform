import {appendFile, readFile, rm, writeFile} from "node:fs/promises";
import {join} from "node:path";
import type {Locator, Page, Route} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  fixtures,
  harness,
  mark,
  marked,
  visit,
  type Session,
} from "./support/viewer.js";

/** The distance from the top of the window to the top of the element. */
const top = (element: Locator): Promise<number> =>
  element.evaluate((node) => Math.round(node.getBoundingClientRect().top));

/** Whether the element holds the focus. */
const focused = (element: Locator): Promise<boolean> =>
  element.evaluate((node) => document.activeElement === node);

/** Answers the request of a script for the page with the answer. */
const answer = async (
  page: Page,
  path: string,
  fulfill: (route: Route) => Promise<void>,
): Promise<void> => {
  await page.route(
    (url) => url.pathname === path,
    (route) =>
      route.request().resourceType() === "fetch"
        ? fulfill(route)
        : route.continue(),
  );
};

/**
 * The first place where the page differs from the page that the server gives
 * now, or null. A script owns what the page element names in
 * data-script-owns, so the comparison leaves that out on both sides.
 */
const differs = (page: Page): Promise<string | null> =>
  page.evaluate(async () => {
    const response = await fetch(location.href, {cache: "no-store"});
    const fresh = new DOMParser().parseFromString(
      await response.text(),
      "text/html",
    );
    const children = (node: Element): ChildNode[] =>
      [...node.childNodes].filter(
        (child) =>
          child.nodeType === Node.ELEMENT_NODE ||
          child.nodeType === Node.TEXT_NODE,
      );
    const differ = (mine: Node, theirs: Node, path: string): string | null => {
      if (!(mine instanceof Element) || !(theirs instanceof Element)) {
        return mine.nodeType === theirs.nodeType &&
          mine.nodeValue === theirs.nodeValue
          ? null
          : `${path}: ${String(mine.nodeValue)} / ${String(theirs.nodeValue)}`;
      }
      const owned = new Set([
        "data-script-owns",
        ...(mine.getAttribute("data-script-owns") ?? "").split(/\s+/),
      ]);
      const facts = (node: Element): string =>
        [
          node.tagName,
          ...[...node.attributes]
            .filter(({name}) => !owned.has(name))
            .map(({name, value}) => `${name}=${value}`)
            .toSorted(),
        ].join(" ");
      const here = `${path} > ${mine.tagName}${mine.id && "#"}${mine.id}`;
      if (facts(mine) !== facts(theirs)) {
        return `${here}: ${facts(mine)} / ${facts(theirs)}`;
      }
      if (owned.has("children")) {
        return null;
      }
      const [left, right] = [children(mine), children(theirs)];
      if (left.length !== right.length) {
        return `${here}: ${String(left.length)} / ${String(right.length)} children`;
      }
      return left.reduce<string | null>(
        (found, child, at) =>
          found ?? differ(child, right[at] as ChildNode, here),
        null,
      );
    };
    return differ(document.documentElement, fresh.documentElement, "");
  });

// A browser without moveBefore takes a child that moves out of the page and
// puts it in again, so each spec runs on both ways to move a child.
describe.each([
  ["with", true],
  ["without", false],
] as const)(
  "an update that moves, adds and removes children in a browser %s moveBefore",
  (_, native) => {
    const viewers = harness();
    let session: Session;
    let bundle: string;
    const line = "a long line of code ".repeat(20).trim();
    const first = "The notes of the spec start here.";
    const heavy = "A paragraph with **strong** words, *stress* and `code`.";

    /** Adds a work item that is ready to the bundle. */
    const add = async (slug: string, title: string): Promise<void> => {
      const work = join(bundle, "work");
      const like = await readFile(join(work, "refund-email-c5rt.md"), "utf8");
      await writeFile(
        join(work, `${slug}.md`),
        like.replaceAll("Refund email", title),
      );
      const index = await readFile(join(work, "index.md"), "utf8");
      await writeFile(
        join(work, "index.md"),
        index.replace(
          "* [Refund ledger entry]",
          `* [${title}](${slug}.md) - ${title}.\n* [Refund ledger entry]`,
        ),
      );
    };
    /** Removes a work item from the bundle. */
    const remove = async (slug: string): Promise<void> => {
      const work = join(bundle, "work");
      await rm(join(work, `${slug}.md`));
      const index = await readFile(join(work, "index.md"), "utf8");
      await writeFile(
        join(work, "index.md"),
        index
          .split("\n")
          .filter((row) => !row.includes(slug))
          .join("\n"),
      );
    };
    /** The work items of the rows of the work list, in their order. */
    const rows = (page: Page): Promise<string[]> =>
      page.$$eval("tr[id]", (trs) =>
        trs.map((tr) => tr.id.replace("item-work-", "")),
      );
    /** The work items of the rows that the server gives now. */
    const served = (page: Page): Promise<string[]> =>
      page.evaluate(async () => {
        const response = await fetch(location.href, {cache: "no-store"});
        const fresh = new DOMParser().parseFromString(
          await response.text(),
          "text/html",
        );
        return Array.from(fresh.querySelectorAll("tr[id]"), (tr) =>
          tr.id.replace("item-work-", ""),
        );
      });

    beforeAll(async () => {
      await viewers.start("agent-track-move-");
      bundle = await viewers.copy(join(fixtures, "order-refunds"));
      await add("refund-notice-n7ce", "Refund notice");
      await appendFile(
        join(bundle, "plan.md"),
        `\n${first}\n\n\`\`\`text\n${line}\n\`\`\`\n\n${heavy}\n`,
      );
      session = await viewers.open(bundle, "light");
      if (!native) {
        await session.page.addInitScript(() => {
          delete (Element.prototype as {moveBefore?: unknown}).moveBefore;
        });
      }
    });
    afterAll(async () => {
      await session.close();
      await viewers.stop();
    });

    it("keeps the focus, the selection and the disclosures of the reader, and shows the page of the server", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/work/", "work");
      await mark(page);
      expect(await page.evaluate(() => "moveBefore" in Element.prototype)).toBe(
        native,
      );
      expect(await rows(page)).toEqual([
        "refund-api-k3ne",
        "refund-email-c5rt",
        "refund-ledger-q7wd",
        "refund-notice-n7ce",
        "refund-report-x4dn",
      ]);
      // The reader opens a disclosure that the server closes, and closes one
      // that the server opens.
      const legend = page.locator("#state-legend");
      const graph = page.locator("#graph-without-a-package");
      expect(await legend.getAttribute("open")).toBeNull();
      expect(await graph.getAttribute("open")).not.toBeNull();
      await legend.locator("summary").click();
      await graph.locator("summary").click();

      // One update brings every change: the page waits while the files change.
      await page.locator("[data-live-pause]").click();
      // The reader stands on the link of the row that moves, and selects a
      // word of it.
      const link = page.getByRole("link", {name: "Refund API", exact: true});
      await link.focus();
      await link.evaluate((node) => {
        const text = node.firstChild as Text;
        getSelection()?.setBaseAndExtent(text, 0, text, "Refund".length);
      });

      await remove("refund-notice-n7ce");
      await add("refund-letter-l3tr", "Refund letter");
      const api = join(bundle, "work", "refund-api-k3ne.md");
      await writeFile(
        api,
        (await readFile(api, "utf8")).replace(
          "criteria:\n",
          "depends_on:\n  - work/refund-report-x4dn\ncriteria:\n",
        ),
      );
      const after = [
        "refund-email-c5rt",
        "refund-ledger-q7wd",
        "refund-letter-l3tr",
        "refund-report-x4dn",
        "refund-api-k3ne",
      ];
      await expect.poll(() => served(page), {timeout: 5000}).toEqual(after);
      // A click of the reader takes the focus out of the row.
      await page
        .getByRole("button", {name: "Show the change"})
        .evaluate((button: HTMLElement) => {
          button.click();
        });
      await expect.poll(() => rows(page), {timeout: 5000}).toEqual(after);

      expect(await marked(page)).toBe(true);
      expect(await focused(link)).toBe(true);
      expect(await page.evaluate(() => getSelection()?.toString())).toBe(
        "Refund",
      );
      expect(await legend.getAttribute("open")).not.toBeNull();
      expect(await graph.getAttribute("open")).toBeNull();
      await expect.poll(() => differs(page), {timeout: 5000}).toBeNull();
      // The pause holds for the session.
      await page.locator("[data-live-pause]").click();
    });

    it("keeps the scroll position of a box in a child that moves", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/plan", "plan");
      await mark(page);
      const code = page.locator("pre", {hasText: line});
      // The spec records the children that leave the text of the plan, to
      // know that the code is the child that moves.
      await code.evaluate((node) => {
        const taken: string[] = [];
        (globalThis as {taken?: string[]}).taken = taken;
        new MutationObserver((records) => {
          for (const record of records) {
            taken.push(...[...record.removedNodes].map((n) => n.nodeName));
          }
        }).observe(node.parentElement as Element, {childList: true});
        node.scrollLeft = 120;
      });
      expect(await code.evaluate((node) => node.scrollLeft)).toBe(120);
      const above = (): Promise<string> =>
        code.evaluate((node) => node.previousElementSibling?.textContent ?? "");
      expect(await above()).toBe(first);

      const file = join(bundle, "plan.md");
      const plan = await readFile(file, "utf8");
      const block = `\`\`\`text\n${line}\n\`\`\`\n\n`;
      expect(plan).toContain(block + heavy);
      await writeFile(
        file,
        plan.replace(block + heavy, `${heavy}\n\n${block}`),
      );
      await expect
        .poll(() => above(), {timeout: 5000})
        .toBe("A paragraph with strong words, stress and code.");

      expect(await marked(page)).toBe(true);
      const taken = await page.evaluate(
        () => (globalThis as {taken?: string[]}).taken,
      );
      expect(taken).toContain("PRE");
      expect(taken).not.toContain("P");
      expect(await code.evaluate((node) => node.scrollLeft)).toBe(120);
      await expect.poll(() => differs(page), {timeout: 5000}).toBeNull();
    });
  },
);

describe("an update of a page of the workflow viewer in place", () => {
  const viewers = harness();
  let session: Session;
  let bundle: string;
  let paragraphs = 0;

  /** Writes a paragraph to the end of the plan and returns it. */
  const change = async (): Promise<string> => {
    paragraphs += 1;
    const text = `A paragraph that an update brings, number ${String(paragraphs)}.`;
    await appendFile(join(bundle, "plan.md"), `\n${text}\n`);
    return text;
  };

  beforeAll(async () => {
    await viewers.start("agent-track-update-");
    bundle = await viewers.copy(join(fixtures, "order-refunds"));
    session = await viewers.open(bundle, "light", {timezone: "Asia/Kolkata"});
  });
  afterAll(async () => {
    await session.close();
    await viewers.stop();
  });

  it("keeps the scroll position, the focus, the selection and the disclosures", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    // The reader closes a group that the server opens, and opens a
    // disclosure that the server closes.
    const group = page.locator("details", {hasText: "Not closed out"}).first();
    const links = page.locator("details", {hasText: "Trace links"}).last();
    const history = page.locator("details", {hasText: "History"}).last();
    expect(await group.getAttribute("open")).not.toBeNull();
    await group.locator("summary").click();
    await links.locator("summary").click();
    const title = await page.title();

    // The reader selects a heading and stands on the summary of the group,
    // some way down the page. The text of the plan ends below the window.
    const heading = page.getByRole("heading", {name: "Scope"});
    await heading.evaluate((node) => {
      getSelection()?.selectAllChildren(node);
    });
    const summary = group.locator("summary");
    await summary.focus();
    await summary.evaluate((node) => {
      scrollBy(0, node.getBoundingClientRect().top - 200);
    });
    expect(await page.evaluate(() => scrollY)).toBeGreaterThan(100);
    const before = await top(summary);

    const text = await change();
    await page.getByText(text).waitFor({state: "attached"});
    expect(await marked(page)).toBe(true);
    // The header got its status row, and the summary is where the reader
    // left it in the window.
    expect(await page.getByRole("status").innerText()).not.toBe("");
    expect(await top(summary)).toBe(before);
    expect(await focused(summary)).toBe(true);
    expect(await page.evaluate(() => getSelection()?.toString())).toBe("Scope");
    expect(await group.getAttribute("open")).toBeNull();
    expect(await links.getAttribute("open")).not.toBeNull();
    expect(await history.getAttribute("open")).toBeNull();
    expect(await page.title()).toBe(title);
  });

  it("keeps the mark of the outline and marks a part that an update brings", async () => {
    const {page, viewer} = session;
    const located = (): Promise<string[]> =>
      page
        .locator('[data-outline] a[aria-current="location"]')
        .evaluateAll((links) => links.map((link) => link.textContent.trim()));
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    await page
      .locator("[data-outline]")
      .getByRole("link", {name: "Objective"})
      .click();
    await expect.poll(() => located()).toEqual(["Objective"]);

    const file = join(bundle, "plan.md");
    const plan = await readFile(file, "utf8");
    await appendFile(file, "\n# Risks of the spec\n\nA risk.\n");
    const added = page
      .locator("[data-outline]")
      .getByRole("link", {name: "Risks of the spec"});
    await added.waitFor({timeout: 5000});
    expect(await marked(page)).toBe(true);
    expect(await located()).toEqual(["Objective"]);
    await added.click();
    await expect.poll(() => located()).toEqual(["Risks of the spec"]);
    await writeFile(file, plan);
    await added.waitFor({state: "detached", timeout: 5000});
  });

  it("gives the page the title of the response", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/plan", "plan");
    await mark(page);
    const before = await page.title();
    expect(before).toContain("Order refunds");
    const file = join(bundle, "plan.md");
    const plan = await readFile(file, "utf8");
    await writeFile(
      file,
      plan.replace("title: Order refunds", "title: Order refunds, again"),
    );
    await expect
      .poll(() => page.title())
      .toBe(before.replace("Order refunds", "Order refunds, again"));
    expect(await marked(page)).toBe(true);
    await writeFile(file, plan);
    await expect.poll(() => page.title()).toBe(before);
  });

  it("marks the place that changed until the reader has had it in view", async () => {
    // The spec moves the clock of the page past the time that a mark waits,
    // so the page has a session of its own.
    const timed = await viewers.open(bundle, "light");
    const {page, viewer} = timed;
    await page.clock.install();
    await visit(page, viewer.base + "/plan", "plan");
    const text = await change();
    const place = page.getByText(text);
    await place.waitFor();
    expect(await page.locator("[data-changed]").count()).toBe(1);
    expect(await place.getAttribute("data-changed")).toBe("new");
    // The mark takes no room: it is an outline.
    expect(
      await place.evaluate((node) => getComputedStyle(node).outlineStyle),
    ).toBe("solid");

    // The place is below the window, so its mark waits for the reader.
    expect(await top(place)).toBeGreaterThan(720);
    await page.clock.runFor(60_000);
    expect(await place.getAttribute("data-changed")).toBe("new");

    await place.scrollIntoViewIfNeeded();
    await expect
      .poll(async () => {
        await page.clock.runFor(4000);
        return place.getAttribute("data-changed");
      })
      .toBe("seen");
    // The mark fades, and not at all for a reader who wants no motion.
    const fade = () =>
      place.evaluate((node) => getComputedStyle(node).transitionDuration);
    expect(await fade()).toBe("0.5s");
    await page.emulateMedia({reducedMotion: "reduce"});
    expect(await fade()).toBe("0s");
    await page.emulateMedia({reducedMotion: "no-preference"});

    await page.clock.runFor(1000);
    expect(await place.getAttribute("data-changed")).toBeNull();
    expect(await place.getAttribute("data-script-owns")).toBeNull();
    await timed.close();
  });

  it("says that the bundle is out of date when an update brings the notice in", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    await mark(page);
    const file = join(bundle, "plan.md");
    const plan = await readFile(file, "utf8");
    await writeFile(file, plan.replace(/^---\n/, "---\n: : broken [\n"));
    const notice = page.locator("[data-out-of-date]");
    await notice.waitFor();
    expect(await marked(page)).toBe(true);
    expect(await page.getByRole("status").innerText()).toMatch(
      /^Updated \d\d:\d\d\. The bundle is out of date\./,
    );
    // The instants that the update brought in have the time of the reader.
    expect(
      await notice.locator('time[data-time="clock"]').getAttribute("title"),
    ).toMatch(/ UTC\+5:30 \(less than a minute ago\)$/);
    expect(
      await notice.locator('time[data-time="age"]').getAttribute("title"),
    ).toMatch(/ UTC\+5:30$/);

    await writeFile(file, plan);
    await notice.waitFor({state: "detached"});
    expect(await marked(page)).toBe(true);
  });

  describe("when the server does not answer with the page", () => {
    /** Changes the plan and waits for the page that loads in its place. */
    const reloaded = async (page: Page): Promise<void> => {
      await mark(page);
      const load = page.waitForEvent("load");
      const text = await change();
      await load;
      await page.getByText(text).waitFor();
      expect(await marked(page)).toBe(false);
    };

    it("loads the page when the answer is an error", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/plan", "plan");
      await answer(page, "/plan", (route) =>
        route.fulfill({status: 500, contentType: "text/html", body: "<p>no"}),
      );
      await reloaded(page);
      await page.unrouteAll();
    });

    it("loads the page when the answer is a page of another build", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/plan", "plan");
      await answer(page, "/plan", async (route) => {
        const response = await route.fetch();
        const body = await response.text();
        await route.fulfill({
          response,
          body: body.replaceAll(
            /\/_\/assets\/[0-9a-f]{16}\//g,
            "/_/assets/0000000000000000/",
          ),
        });
      });
      await reloaded(page);
      await page.unrouteAll();
    });

    it("loads the page when the answer is the page of another path", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/plan", "plan");
      await answer(page, "/plan", (route) =>
        route.fulfill({status: 302, headers: {location: "/decisions/"}}),
      );
      await reloaded(page);
      await page.unrouteAll();
    });

    it("loads the page when the answer does not come", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/plan", "plan");
      await answer(page, "/plan", (route) => route.abort());
      await reloaded(page);
      await page.unrouteAll();
    });
  });
});
