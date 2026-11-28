import {writeFile} from "node:fs/promises";
import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {added, decisions, lengthen, runs} from "./support/long-bundle.js";
import {
  audit,
  crawl,
  fixtures,
  harness,
  mark,
  marked,
  sideways,
  visit,
  type Session,
} from "./support/viewer.js";

const phone = {width: 390, height: 844};
const wide = {width: 1280, height: 720};

// The long bundle has the two decisions of order-refunds, one settled and
// one open, and the decisions that lengthen adds.
const all =
  2 +
  decisions.settled.length +
  decisions.deprecated.length +
  decisions.open.length;
// The records that hold the word "voucher", in the order of the page. The
// old card rule holds it in the title of the decision that replaced it.
const vouchers = [
  "Voucher limit for one shopper",
  "Voucher for a damaged parcel",
  "Voucher for a late parcel",
  "Old card rule of the support desk",
  "Old voucher rule of the support desk",
];

/**
 * The titles of the records that the reader sees: a record that the filter
 * hides, or that is in a closed group, is not one of them.
 */
const seen = (page: Page): Promise<string[]> =>
  page.evaluate(() =>
    [...document.querySelectorAll("[data-filter] ~ * [data-filter-row]")]
      .filter((row) => row.checkVisibility())
      .map((row) => row.querySelector("a")?.textContent ?? ""),
  );

/** The number of records that the filter does not hide. */
const kept = (page: Page): Promise<number> =>
  page.evaluate(
    () =>
      [
        ...document.querySelectorAll("[data-filter] ~ * [data-filter-row]"),
      ].filter((row) => !row.closest("[hidden]")).length,
  );

const field = (page: Page, name: string): Locator =>
  page.getByRole("searchbox", {name, exact: true});

const result = (page: Page): Locator => page.locator("[data-filter-result]");

/** The button of the value of a facet; its name ends with its count. */
const value = (page: Page, facet: string, word: string): Locator =>
  page
    .getByRole("group", {name: facet, exact: true})
    .getByRole("button", {name: new RegExp(`^${word} \\d+$`)});

/** The query and the fragment of the address of the page. */
const asked = (page: Page): string => {
  const url = new URL(page.url());
  return url.search + url.hash;
};

const isOpen = (page: Page, selector: string): Promise<boolean> =>
  page.locator(selector).evaluate((details) => details.hasAttribute("open"));

/** The choices of open and closed that the browser tab keeps. */
const choices = (page: Page): Promise<string[]> =>
  page.evaluate(() =>
    Object.keys(sessionStorage).filter((key) =>
      key.startsWith("agent-cli-workflow-disclosures:"),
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

const top = (element: Locator): Promise<number> =>
  element.evaluate((node) => Math.round(node.getBoundingClientRect().top));

const viewers = harness();
let bundle: string;

beforeAll(async () => {
  await viewers.start("agent-cli-filter-");
  bundle = await viewers.copy(join(fixtures, "order-refunds"));
  await lengthen(bundle);
});
afterAll(async () => {
  await viewers.stop();
});

describe("the filter of a long list", () => {
  let session: Session;

  beforeAll(async () => {
    session = await viewers.open(bundle, "light");
    await session.page.setViewportSize(wide);
  });
  afterAll(async () => {
    await session.close();
  });

  it("stays hidden on a page without its scripts, where a key of the summary leads to its place", async () => {
    const {page, viewer, close} = await viewers.open(bundle, "light", {
      javaScript: false,
    });
    await page.goto(viewer.base + "/decisions/");
    expect(await page.locator("[data-filter-form]").isHidden()).toBe(true);
    expect(await page.locator("[data-filter-row]").count()).toBe(all);
    expect(await kept(page)).toBe(all);
    await page.goto(viewer.base + "/log/");
    await page
      .getByRole("table", {name: "Runs by skill"})
      .getByRole("link", {name: "settling-questions"})
      .click();
    expect(asked(page)).toBe("#find");
    expect(await page.locator("#find").count()).toBe(1);
    await close();
  });

  it("shows the field, the values of the facet and the number of records above the list", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const form = page.getByRole("search");
    await form.waitFor();
    expect(await field(page, "Find a decision").inputValue()).toBe("");
    expect(await result(page).innerText()).toBe(`${String(all)} decisions`);
    const states = page.getByRole("group", {name: "State", exact: true});
    expect(await states.getByRole("button").allTextContents()).toEqual([
      `settled ${String(decisions.settled.length + 1)}`,
      `not settled ${String(decisions.open.length + 1)}`,
      `deprecated ${String(decisions.deprecated.length)}`,
    ]);
    expect(
      await states
        .getByRole("button")
        .evaluateAll((buttons) =>
          buttons.map((button) => button.getAttribute("aria-pressed")),
        ),
    ).toEqual(["false", "false", "false"]);
    // The control stands between the summary and the first record.
    const first = page.locator("[data-filter-row]").first();
    expect(await top(form)).toBeGreaterThan(
      await top(page.locator(".record-summary")),
    );
    expect(await top(form)).toBeLessThan(await top(first));
    // The number of records is a status that assistive technology reads
    // when it changes.
    expect(await result(page).evaluate((node) => node.tagName)).toBe("OUTPUT");
    expect(await page.getByRole("status").count()).toBeGreaterThan(0);
  });

  it("finds the records that hold every word, whatever the case and the diacritics", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const words = field(page, "Find a decision");
    await words.fill("voucher");
    expect(await seen(page)).toEqual(vouchers);
    await expect
      .poll(() => result(page).innerText())
      .toBe(`5 of ${String(all)} decisions`);
    await words.fill("LATE  Voucher");
    expect(await seen(page)).toEqual([vouchers[2], vouchers[4]]);
    await words.fill("damaged voucher parcel");
    expect(await seen(page)).toEqual([vouchers[1], vouchers[3]]);
    await words.fill("damaged voucher desk");
    expect(await seen(page)).toEqual([vouchers[3]]);
    await words.fill("cafe");
    expect(await seen(page)).toEqual([
      "Café orders refund in cash",
      "Old ledger rule of the support desk",
    ]);
    await words.fill("Café ORDERS");
    expect(await seen(page)).toEqual([
      "Café orders refund in cash",
      "Old ledger rule of the support desk",
    ]);
    // The words match the text of a record that the reader sees, such as
    // the word of its state.
    await words.fill("verified dana");
    expect(await seen(page)).toEqual(["Refund within one day"]);
    await words.fill("");
    expect(await kept(page)).toBe(all);
  });

  it("says the number of records one time, after the reader stops typing", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    await result(page).evaluate((output) => {
      const counts = globalThis as {said?: string[]};
      counts.said = [];
      new MutationObserver(() => {
        counts.said?.push(output.textContent);
      }).observe(output, {childList: true, characterData: true, subtree: true});
    });
    await field(page, "Find a decision").focus();
    await page.keyboard.type("voucher");
    // The lists follow each key at once, and the status waits.
    expect(await seen(page)).toEqual(vouchers);
    expect(await result(page).innerText()).toBe(`${String(all)} decisions`);
    await expect
      .poll(() => result(page).innerText())
      .toBe(`5 of ${String(all)} decisions`);
    expect(
      await page.evaluate(() => (globalThis as {said?: string[]}).said),
    ).toEqual([`5 of ${String(all)} decisions`]);
  });

  it("narrows the lists with the values of a facet and opens a folded group that holds a match", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + "/decisions/", "decisions");
    expect(await isOpen(page, "#deprecated")).toBe(false);
    const deprecated = value(page, "State", "deprecated");
    await deprecated.click();
    expect(await deprecated.getAttribute("aria-pressed")).toBe("true");
    expect(await isOpen(page, "#deprecated")).toBe(true);
    expect((await seen(page)).toSorted()).toEqual(
      decisions.deprecated.toSorted(),
    );
    // A group without a match takes no room.
    expect(await page.getByRole("region", {name: /^Settled/}).count()).toBe(0);
    expect(await page.getByRole("region", {name: /^Needs you/}).count()).toBe(
      0,
    );
    expect(await result(page).innerText()).toBe(
      `${String(decisions.deprecated.length)} of ${String(all)} decisions`,
    );
    expect(asked(page)).toBe("?find-state=deprecated");

    // Two values of one facet show the records of both.
    const open = value(page, "State", "not settled");
    await open.click();
    expect(await kept(page)).toBe(
      decisions.deprecated.length + decisions.open.length + 1,
    );
    expect(asked(page)).toBe("?find-state=deprecated&find-state=not-settled");
    // The words narrow what the values show.
    await field(page, "Find a decision").fill("voucher");
    expect(await seen(page)).toEqual([vouchers[0], vouchers[3], vouchers[4]]);
    await field(page, "Find a decision").fill("");

    // The group that the filter opened is closed again, and the page keeps
    // no choice of the reader for it.
    await open.click();
    await deprecated.click();
    expect(await deprecated.getAttribute("aria-pressed")).toBe("false");
    expect(await kept(page)).toBe(all);
    expect(await isOpen(page, "#deprecated")).toBe(false);
    await settled(page);
    expect(await choices(page)).toEqual([]);
    expect(
      await page
        .locator("#deprecated")
        .evaluate((details) => [
          details.getAttribute("data-script-owns"),
          details.getAttribute("data-held-open"),
          details.hasAttribute("hidden"),
        ]),
    ).toEqual([null, null, false]);
    expect(asked(page)).toBe("");
  });

  it("says in the outline that a section without a match is not available", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const outline = page.locator("[data-outline]");
    const link = (name: string): Locator =>
      outline.getByRole("link", {name, exact: true});
    /** The names of the links that the Tab key reaches in the outline. */
    const reached = (): Promise<string[]> =>
      outline
        .locator("a")
        .evaluateAll((links) =>
          links
            .filter((a) => (a as HTMLElement).tabIndex === 0)
            .map((a) => a.textContent.trim()),
        );
    expect(await reached()).toEqual(["Needs you", "Settled", "Deprecated"]);
    expect(await outline.locator("[aria-disabled]").count()).toBe(0);
    const plain = await link("Settled").evaluate(
      (node) => getComputedStyle(node).color,
    );

    // Only the deprecated decisions match, so the page hides the two other
    // sections.
    await value(page, "State", "deprecated").click();
    await expect.poll(reached).toEqual(["Deprecated"]);
    for (const name of ["Needs you", "Settled"]) {
      expect(await link(name).isDisabled(), name).toBe(true);
    }
    expect(await link("Deprecated").isDisabled()).toBe(false);
    expect(
      await link("Settled").evaluate((node) => getComputedStyle(node).color),
    ).not.toBe(plain);
    // The link leads nowhere while its section is hidden.
    const before = asked(page);
    await link("Settled").evaluate((node: HTMLElement) => {
      node.click();
    });
    expect(asked(page)).toBe(before);
    await link("Deprecated").click();
    expect(asked(page)).toBe(before + "#deprecated");
    await audit(page, "the outline of a filtered list");

    // A page that the address filters starts in the same state.
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    await expect.poll(reached).toEqual(["Deprecated"]);

    // Without the filter every link leads to its section again.
    await value(page, "State", "deprecated").click();
    await expect.poll(reached).toEqual(["Needs you", "Settled", "Deprecated"]);
    expect(await outline.locator("[aria-disabled]").count()).toBe(0);
    await link("Settled").click();
    expect(asked(page)).toBe("#settled");
  });

  it("leaves a group as the reader chose it", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + "/decisions/", "decisions");
    await page.locator("#deprecated > summary").click();
    await settled(page);
    expect(await choices(page)).toHaveLength(1);
    const deprecated = value(page, "State", "deprecated");
    await deprecated.click();
    await deprecated.click();
    await settled(page);
    expect(await isOpen(page, "#deprecated")).toBe(true);

    // A group that the reader closed opens for a match, and closes again.
    await page.locator("#deprecated > summary").click();
    await settled(page);
    await field(page, "Find a decision").fill("old ledger");
    expect(await isOpen(page, "#deprecated")).toBe(true);
    expect(await seen(page)).toEqual(["Old ledger rule of the support desk"]);
    await field(page, "Find a decision").fill("");
    await settled(page);
    expect(await isOpen(page, "#deprecated")).toBe(false);
    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(await isOpen(page, "#deprecated")).toBe(false);
    await page.evaluate(() => {
      sessionStorage.clear();
    });
  });

  it("says that no record matches, with a button that clears the filter", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const words = field(page, "Find a decision");
    const empty = page.getByText("No decision matches the filter.");
    expect(await empty.isVisible()).toBe(false);
    await value(page, "State", "settled").click();
    await words.fill("zzzz");
    expect(await seen(page)).toEqual([]);
    expect(await empty.isVisible()).toBe(true);
    await expect
      .poll(() => result(page).innerText())
      .toBe(`0 of ${String(all)} decisions`);
    await page.getByRole("button", {name: "Clear the filter"}).click();
    expect(await empty.isVisible()).toBe(false);
    expect(await kept(page)).toBe(all);
    expect(await words.inputValue()).toBe("");
    expect(
      await words.evaluate((node) => document.activeElement === node),
    ).toBe(true);
    expect(
      await value(page, "State", "settled").getAttribute("aria-pressed"),
    ).toBe("false");
    expect(await result(page).innerText()).toBe(`${String(all)} decisions`);
    expect(asked(page)).toBe("");
  });

  it("empties the field with Escape, and has no shortcut of one key", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    const words = field(page, "Find a decision");
    await words.fill("voucher");
    await words.press("Escape");
    expect(await words.inputValue()).toBe("");
    expect(await kept(page)).toBe(all);
    expect(asked(page)).toBe("");
    await words.blur();
    for (const key of ["/", "f", "s"]) {
      await page.keyboard.press(key);
    }
    expect(
      await words.evaluate((node) => document.activeElement === node),
    ).toBe(false);
    expect(await words.inputValue()).toBe("");
  });

  it("keeps what the reader asks in the address, for a reload, the way back and a copied link", async () => {
    const {page, viewer} = session;
    await visit(page, viewer.base + "/decisions/", "decisions");
    await field(page, "Find a decision").fill("refund the");
    await value(page, "State", "settled").click();
    expect(asked(page)).toBe("?find=refund+the&find-state=settled");
    const found = await seen(page);
    expect(found).toEqual([
      "Hold a refund above the fraud limit",
      "Show the refund on the order page",
      "Card refunds go back to the card",
      "Refund in the currency of the order",
      "Refund the delivery fee of a late parcel",
    ]);
    const restored = async (at: Page, label: string): Promise<void> => {
      expect(await seen(at), label).toEqual(found);
      expect(await field(at, "Find a decision").inputValue(), label).toBe(
        "refund the",
      );
      expect(
        await value(at, "State", "settled").getAttribute("aria-pressed"),
        label,
      ).toBe("true");
      expect(await result(at).innerText(), label).toBe(
        `5 of ${String(all)} decisions`,
      );
    };

    await page.reload();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    await restored(page, "reload");

    await page.getByRole("link", {name: found[0], exact: true}).click();
    await page.waitForURL(/\/decisions\/hold-a-refund/);
    await page.goBack();
    await page.locator("[data-live-pause]:not([hidden])").waitFor();
    expect(asked(page)).toBe("?find=refund+the&find-state=settled");
    await restored(page, "back");

    const copy = await page.context().newPage();
    await visit(copy, page.url(), "copied link");
    await restored(copy, "copied link");
    await copy.close();

    // A link to a record of the page leads to it with the filter.
    await visit(
      page,
      `${viewer.base}/decisions/?find-state=settled#settled-2026-11-09`,
      "fragment",
    );
    expect(await kept(page)).toBe(decisions.settled.length + 1);
    expect(
      await page
        .locator("#settled-2026-11-09")
        .evaluate((row) => row.matches(":target")),
    ).toBe(true);
  });

  it("sets the skill of the log from a key of the summary, and the way back shows the whole log", async () => {
    const {page, viewer} = session;
    await page.evaluate(() => {
      sessionStorage.clear();
    });
    await visit(page, viewer.base + "/log/", "log");
    const days = page.locator("details.record-group");
    const total = await page.locator("[data-filter-row]").count();
    expect(total).toBe(9 + Object.values(runs).flat().length);
    expect(
      await days.evaluateAll(
        (all) => all.filter((d) => d.hasAttribute("open")).length,
      ),
    ).toBe(1);
    await page
      .getByRole("table", {name: "Runs by skill"})
      .getByRole("link", {name: "settling-questions"})
      .click();
    await expect
      .poll(() => asked(page))
      .toBe("?find-skill=settling-questions#find");
    const skill = value(page, "Skill", "settling-questions");
    expect(await skill.getAttribute("aria-pressed")).toBe("true");
    const mine =
      1 +
      Object.values(runs)
        .flat()
        .filter((name) => name === "settling-questions").length;
    expect(await seen(page)).toHaveLength(mine);
    expect(await result(page).innerText()).toBe(
      `${String(mine)} of ${String(total)} runs`,
    );
    // Each day with a run of the skill is open, and the other days take no
    // room.
    expect(
      await days.evaluateAll((all) =>
        all
          .filter((d) => !d.hasAttribute("hidden"))
          .map((d) => [d.id, d.hasAttribute("open")]),
      ),
    ).toEqual([
      ["day-2026-11-13", true],
      ["day-2026-11-12", true],
      ["day-2026-11-09", true],
    ]);
    // The first day that shows has the rule above the days.
    expect(
      await page
        .locator("#day-2026-11-13")
        .evaluate((day) => getComputedStyle(day).borderTopWidth),
    ).toBe("1px");
    // The key of another skill takes the place of the first one.
    await page
      .getByRole("table", {name: "Runs by skill"})
      .getByRole("link", {name: "writing-plan"})
      .click();
    await expect.poll(() => asked(page)).toBe("?find-skill=writing-plan#find");
    expect(await skill.getAttribute("aria-pressed")).toBe("false");
    expect(await seen(page)).toHaveLength(2);

    // The second key took the place of the first one in the history, so one
    // step back shows the whole log.
    await page.goBack();
    await expect.poll(() => asked(page)).toBe("");
    await expect.poll(() => kept(page)).toBe(total);
    await settled(page);
    expect(
      await days.evaluateAll((all) =>
        all.filter((d) => d.hasAttribute("open")).map((d) => d.id),
      ),
    ).toEqual(["day-2026-11-15"]);
    expect(await choices(page)).toEqual([]);
    await page.goForward();
    await expect.poll(() => asked(page)).toBe("?find-skill=writing-plan#find");
    await expect.poll(() => seen(page)).toHaveLength(2);
  });

  it("finds findings, work items, proofs and questions by their facets", async () => {
    const {page, viewer} = session;
    const findings = String(2 + added.findings);
    const items = String(4 + added.items);
    const questions = String(2 + added.questions);
    for (const [path, name, facet, word, said] of [
      [
        "/critiques/",
        "Find a finding",
        "Severity",
        "low",
        `4 of ${findings} findings`,
      ],
      [
        "/critiques/",
        "Find a finding",
        "Disposition",
        "no disposition",
        `13 of ${findings} findings`,
      ],
      [
        "/critiques/refund-plan-phue",
        "Find a finding",
        "Severity",
        "high",
        `5 of ${findings} findings`,
      ],
      [
        "/work/",
        "Find a work item",
        "State",
        "to implement",
        `${String(added.items)} of ${items} work items`,
      ],
      [
        "/verdicts/",
        "Find a work item",
        "Proof",
        "failing",
        `1 of ${items} work items`,
      ],
      [
        "/research/",
        "Find a question",
        "State",
        "answered",
        `1 of ${questions} questions`,
      ],
      [
        "/research/refund-sources-4hki",
        "Find a question",
        "State",
        "open",
        `13 of ${questions} questions`,
      ],
    ] as const) {
      await visit(page, viewer.base + path, path);
      await field(page, name).waitFor();
      await value(page, facet, word).click();
      expect(await result(page).innerText(), path).toBe(said);
      expect(await kept(page), path).toBe(Number(said.split(" ")[0]));
    }
    // A package of the work page without a match takes no room.
    await visit(page, viewer.base + "/work/?find=zzzz", "work");
    expect(
      await page.locator("section.work-package:not([hidden])").count(),
    ).toBe(0);
    expect(
      await page.getByText("No work item matches the filter.").isVisible(),
    ).toBe(true);
  });

  it(
    "filters the records that an update brings in, and keeps the field and the pressed values",
    {timeout: 60_000},
    async () => {
      const own = await viewers.copy(join(fixtures, "order-refunds"));
      await lengthen(own);
      const {page, viewer, close} = await viewers.open(own, "light");
      await visit(page, viewer.base + "/decisions/", "decisions");
      await mark(page);
      const words = field(page, "Find a decision");
      await words.fill("voucher");
      await value(page, "State", "settled").click();
      await words.focus();
      const before = await seen(page);
      expect(before).toEqual([vouchers[1], vouchers[2]]);
      const decision = (title: string): string =>
        `---\ntype: Workflow Decision\nschema: workflow/decision/1\ntitle: ${title}\ndescription: ${title}.\ngenerated: {by: settling-questions/7.0.0, at: 2026-11-10T12:00:00Z}\nstate: settled\nowner: payments\nanswers: []\n---\n\n# Decision\n\n${title}.\n`;
      await writeFile(
        join(own, "decisions", "voucher-for-a-lost-parcel-zzza.md"),
        decision("Voucher for a lost parcel"),
      );
      await writeFile(
        join(own, "decisions", "refund-a-lost-parcel-zzzb.md"),
        decision("Refund a lost parcel"),
      );
      await expect
        .poll(() => result(page).innerText(), {timeout: 30_000})
        .toBe(`3 of ${String(all + 2)} decisions`);
      expect(await seen(page)).toEqual([
        vouchers[1],
        "Voucher for a lost parcel",
        vouchers[2],
      ]);
      // The record that does not match is in the page, and hidden.
      expect(
        await page
          .getByRole("link", {name: "Refund a lost parcel", exact: true})
          .isHidden(),
      ).toBe(true);
      expect(await words.inputValue()).toBe("voucher");
      expect(
        await words.evaluate((node) => document.activeElement === node),
      ).toBe(true);
      expect(
        await value(page, "State", "settled").getAttribute("aria-pressed"),
      ).toBe("true");
      // The update brought the new counts of the values.
      expect(await value(page, "State", "settled").textContent()).toBe(
        `settled ${String(decisions.settled.length + 3)}`,
      );
      expect(asked(page)).toBe("?find=voucher&find-state=settled");
      expect(await marked(page)).toBe(true);
      await close();
    },
  );
});

describe.each(["light", "dark"] as const)(
  "the filter of a long list in %s mode",
  (scheme) => {
    let session: Session;

    beforeAll(async () => {
      session = await viewers.open(bundle, scheme);
    });
    afterAll(async () => {
      await session.close();
    });

    it(
      "meets WCAG 2.2 AA with words, with pressed values and with no match",
      crawl,
      async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        for (const path of [
          "/decisions/",
          "/decisions/?find=refund&find-state=settled&find-state=deprecated",
          "/decisions/?find=zzzz",
          "/log/?find-skill=settling-questions",
          "/critiques/?find-severity=high",
        ]) {
          await visit(page, viewer.base + path, path);
          await page.getByRole("search").waitFor();
          await audit(page, `${path} in ${scheme} mode`);
        }
      },
    );

    it("folds the facets on a phone, where the first record stays on the first screen", async () => {
      const {page, viewer} = session;
      await page.setViewportSize(phone);
      for (const path of ["/decisions/", "/verdicts/"]) {
        await visit(page, viewer.base + path, path);
        const more = page.getByRole("button", {name: /^Filter by /});
        expect(await more.getAttribute("aria-expanded"), path).toBe("false");
        expect(
          await page.locator("[data-filter-value]").first().isVisible(),
          path,
        ).toBe(false);
        const first = page
          .locator("[data-filter] ~ * [data-filter-row]")
          .filter({visible: true})
          .first();
        expect(await top(first), path).toBeLessThan(phone.height);
      }
      await visit(page, viewer.base + "/critiques/", "critiques");
      const more = page.getByRole("button", {
        name: "Filter by disposition and severity",
      });
      await more.click();
      expect(await more.getAttribute("aria-expanded")).toBe("true");
      await value(page, "Severity", "high").click();
      expect(await result(page).innerText()).toBe(
        `5 of ${String(2 + added.findings)} findings`,
      );
      // Each control is a target of 24 by 24 CSS pixels or more.
      const sizes = await page
        .getByRole("search")
        .locator("button:visible, input")
        .evaluateAll((controls) =>
          controls.map((control) => {
            const box = control.getBoundingClientRect();
            return Math.min(box.width, box.height);
          }),
        );
      expect(sizes.length).toBeGreaterThan(6);
      expect(Math.min(...sizes)).toBeGreaterThanOrEqual(24);
      await audit(page, `the facets on a phone in ${scheme} mode`);
      await more.click();
      expect(await more.getAttribute("aria-expanded")).toBe("false");
      expect(await value(page, "Severity", "high").isVisible()).toBe(false);
      // The folded facets keep their pressed value.
      expect(await result(page).innerText()).toBe(
        `5 of ${String(2 + added.findings)} findings`,
      );

      // A value that the address chose unfolds the facets.
      await visit(
        page,
        viewer.base + "/log/?find-skill=settling-questions",
        "log",
      );
      expect(
        await page
          .getByRole("button", {name: "Filter by skill"})
          .getAttribute("aria-expanded"),
      ).toBe("true");
      expect(await value(page, "Skill", "settling-questions").isVisible()).toBe(
        true,
      );
      await audit(page, `the log on a phone in ${scheme} mode`);
    });

    it("fits the width of a phone with the facets folded, unfolded and with no match", async () => {
      const {page, viewer} = session;
      for (const width of [phone.width, 320]) {
        await page.setViewportSize({width, height: phone.height});
        for (const path of [
          "/decisions/",
          "/decisions/?find-state=settled",
          "/decisions/?find=zzzz",
          "/log/?find-skill=settling-questions",
          "/critiques/?find-severity=high&find-disposition=no-disposition",
          "/work/?find-state=to-implement",
          "/verdicts/?find-proof=failing",
          "/research/?find-state=open",
        ]) {
          await visit(page, viewer.base + path, path);
          await page.getByRole("search").waitFor();
          expect(
            await sideways(page),
            `${path} at ${String(width)}px`,
          ).toBeLessThanOrEqual(0);
        }
      }
    });
  },
);
