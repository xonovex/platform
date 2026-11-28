import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  audit,
  fixtures,
  harness,
  sideways,
  visit,
  type Session,
} from "./support/viewer.js";

// order-refunds has an action that waits in five of its phases, one of them
// the fix of a failing criterion, and its next action is in Decisions.
const bundle = join(fixtures, "order-refunds");
// return-labels has a next action with a long sentence.
const long = join(fixtures, "return-labels");
const wide = {width: 1280, height: 800};
const phone = {width: 390, height: 844};
const names = [
  "Research",
  "Decisions",
  "Plan",
  "Critique",
  "Work",
  "Validation",
  "Delivery",
  "Close-out",
];

interface Box {
  left: number;
  right: number;
  top: number;
  bottom: number;
}

const nowhere: Box = {
  left: Number.NaN,
  right: Number.NaN,
  top: Number.NaN,
  bottom: Number.NaN,
};

/** The edges of each element in the window, in whole pixels. */
function boxes(parts: Locator): Promise<Box[]> {
  return parts.evaluateAll((all) =>
    all.map((part) => {
      const at = part.getBoundingClientRect();
      return {
        left: Math.round(at.left),
        right: Math.round(at.right),
        top: Math.round(at.top),
        bottom: Math.round(at.bottom),
      };
    }),
  );
}

/** The edges of the first of the elements, or no place for none. */
async function box(part: Locator): Promise<Box> {
  const [first] = await boxes(part);
  return first ?? nowhere;
}

/** The fill and the ink of an element. */
function colors(part: Locator): Promise<[string, string]> {
  return part.evaluate((node) => {
    const style = getComputedStyle(node);
    return [style.backgroundColor, style.color];
  });
}

/** The text of an element as the reader sees it, on one line. */
async function shown(part: Locator): Promise<string> {
  const text = await part.innerText();
  return text.replaceAll(/\s+/g, " ").trim();
}

/** The text of each of the elements as the reader sees it, on one line. */
async function allShown(parts: Locator): Promise<string[]> {
  const texts = await parts.allInnerTexts();
  return texts.map((text) => text.replaceAll(/\s+/g, " ").trim());
}

/** The phase of the map with the name. */
function phase(page: Page, name: string): Locator {
  return page.locator(".phase-map__phase").filter({
    has: page.locator(".phase-map__name", {hasText: name}),
  });
}

/** The values in rising order. */
function rising(values: readonly number[]): number[] {
  return values.toSorted((a, b) => a - b);
}

describe.each(["light", "dark"] as const)(
  "the overview of a change of the workflow viewer in %s mode",
  (scheme) => {
    const viewers = harness();
    let session: Session;

    beforeAll(async () => {
      await viewers.start("agent-cli-overview-");
      session = await viewers.open(bundle, scheme);
    });
    afterAll(async () => {
      await session.close();
      await viewers.stop();
    });

    describe("the headline", () => {
      it("says the next action in the largest type of the page, below the name of the change", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const head = page.locator("main header").first();
        expect(await allShown(head.locator("> *"))).toEqual([
          "CHANGE order-refunds",
          "Order refunds",
          "Next: settle 1 decision.",
          "Skill: settling-questions. Owner: finance.",
        ]);
        expect(await shown(page.getByRole("heading", {level: 1}))).toBe(
          "Order refunds",
        );
        // The headline has the display font at the top of the type scale,
        // and no other text of the page is as large.
        const headline = head.locator(".page-head__headline");
        const type = await headline.evaluate((node) => ({
          family: getComputedStyle(node).fontFamily,
          size: Number.parseFloat(getComputedStyle(node).fontSize),
          next: Math.max(
            ...[...document.querySelectorAll("body *")]
              .filter(
                (element) =>
                  !node.contains(element) &&
                  element.getClientRects().length > 0,
              )
              .map((element) =>
                Number.parseFloat(getComputedStyle(element).fontSize),
              ),
          ),
        }));
        expect(type.family).toContain("Space Grotesk");
        expect(type.size).toBe(60);
        expect(type.next).toBeLessThan(type.size);
        await audit(page, `the overview, ${scheme}`);
      });

      it("shows the headline and the whole first row of the phases on the first screen", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const headline = await box(page.locator(".page-head__headline"));
        expect(headline.top).toBeGreaterThan(0);
        const panels = await boxes(page.locator(".phase-map__panel"));
        expect(panels).toHaveLength(8);
        expect(
          Math.max(...panels.slice(0, 4).map((panel) => panel.bottom)),
        ).toBeLessThan(wide.height);
      });

      it("keeps a long sentence inside a phone, with what needs the reader or the phases on the first screen", async () => {
        const other = await viewers.open(long, scheme);
        try {
          const {page, viewer} = other;
          await page.setViewportSize(phone);
          await visit(page, viewer.base + "/", "overview");
          const headline = page.locator(".page-head__headline");
          expect(await shown(headline)).toBe(
            "Next: prepare the delivery of 3 work items.",
          );
          const at = await box(headline);
          expect(at.left).toBeGreaterThanOrEqual(0);
          expect(at.right).toBeLessThanOrEqual(phone.width);
          expect(
            await headline.evaluate(
              (node) => node.scrollWidth <= node.clientWidth,
            ),
          ).toBe(true);
          expect(await sideways(page)).toBe(0);
          const panels = await boxes(page.locator(".board > *"));
          expect(Math.min(...panels.map((panel) => panel.top))).toBeLessThan(
            phone.height,
          );
          await audit(page, `a long headline on a phone, ${scheme}`);
        } finally {
          await other.close();
        }
      });
    });

    describe("the map of the phases", () => {
      it("shows the eight phases in two rows of four, with an arrow from each phase to the next", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const map = page
          .getByRole("region", {name: "Phases"})
          .locator(".phase-map");
        expect(await allShown(map.locator(".phase-map__name"))).toEqual(names);
        const panels = await boxes(map.locator(".phase-map__panel"));
        const rows = [panels.slice(0, 4), panels.slice(4)];
        for (const row of rows) {
          expect(new Set(row.map((panel) => panel.top)).size).toBe(1);
          expect(new Set(row.map((panel) => panel.bottom)).size).toBe(1);
          expect(row.map((panel) => panel.left)).toEqual(
            rising(row.map((panel) => panel.left)),
          );
        }
        const [first = [], second = []] = rows;
        expect(second.map((panel) => panel.left)).toEqual(
          first.map((panel) => panel.left),
        );
        expect(second[0]?.top).toBeGreaterThan(first[0]?.bottom ?? 0);

        // An arrow fills the room between two panels of a row.
        const arrows = await boxes(map.locator(".phase-map__arrow"));
        expect(arrows).toHaveLength(7);
        const between = [0, 1, 2, 4, 5, 6].map((i) => ({
          arrow: arrows[i] ?? nowhere,
          from: panels[i] ?? nowhere,
          to: panels[i + 1] ?? nowhere,
        }));
        for (const {arrow, from, to} of between) {
          expect(arrow.left).toBeGreaterThanOrEqual(from.right);
          expect(arrow.right).toBeLessThanOrEqual(to.left);
          expect(arrow.right - arrow.left).toBeGreaterThan(16);
          expect(arrow.top).toBeGreaterThan(to.top);
          expect(arrow.bottom).toBeLessThan(to.bottom);
        }
        // The arrow into the second row points down at its first panel,
        // below the first row.
        const turn = arrows[3] ?? nowhere;
        const [above = nowhere, below = nowhere] = [panels[3], panels[4]];
        expect(turn.top).toBeGreaterThan(above.bottom);
        expect(turn.bottom).toBeLessThanOrEqual(below.top);
        expect(turn.left).toBeGreaterThan(below.left);
        expect(turn.right).toBeLessThan(below.right);
      });

      it("gives each phase its name as a link, its count with a bar, the word of its status and its documents", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const work = phase(page, "Work").locator(".phase-map__panel");
        expect(await shown(work)).toBe(
          "Work 3 of 4 work items in progress 4 documents",
        );
        expect(
          await work.getByRole("link", {name: "Work"}).getAttribute("href"),
        ).toBe("/work/");
        expect(
          await work.locator(".status-mark").getAttribute("data-mark"),
        ).toBe("in-progress");
        // The bar shows the finished share of what the phase counts.
        const bar = await box(work.locator(".meter__bar"));
        const done = await box(
          work.locator('.meter__fill[data-tone="positive"]'),
        );
        const share = (done.right - done.left) / (bar.right - bar.left);
        expect(share).toBeGreaterThan(0.7);
        expect(share).toBeLessThanOrEqual(0.75);
        // A phase that counts nothing has no count and no bar, and a phase
        // without a page has no link.
        const close = phase(page, "Close-out").locator(".phase-map__panel");
        expect(await shown(close)).toBe("Close-out not started 0 documents");
        expect(await close.locator(".meter__bar").count()).toBe(0);
        expect(await close.getByRole("link").count()).toBe(0);
        // The figures of the change are one band at the foot of the panel.
        const band = page
          .getByRole("region", {name: "Phases"})
          .locator(".stat-group--band");
        expect(await shown(band)).toMatch(
          /^PHASES DONE 0 of 8 WORK ITEMS 4 LATEST RUN \d+ \w+ ago$/,
        );
        const cells = await boxes(band.locator(".stat"));
        expect(cells).toHaveLength(3);
        expect(new Set(cells.map((cell) => cell.top)).size).toBe(1);
        const map = await box(page.locator(".phase-map"));
        const foot = await box(band);
        expect(foot.top).toBeGreaterThanOrEqual(map.bottom);
      });

      it("marks the phase of the next action as the one panel on the strong fill, and says so in words", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const next = page.locator(".phase-map__phase[data-next]");
        expect(await next.count()).toBe(1);
        expect(await shown(next.locator(".phase-map__panel"))).toBe(
          "NEXT ACTION Decisions 1 of 2 decisions needs you 2 documents",
        );
        // The strong fill with the canvas color as its ink is the pair of
        // the page that the rail shows as selected.
        const [fill, ink] = await colors(
          page.locator('.sidebar-nav__link[aria-current="page"]'),
        );
        expect(await colors(next.locator(".phase-map__panel"))).toEqual([
          fill,
          ink,
        ]);
        const fills = await page
          .locator(".phase-map__panel")
          .evaluateAll((all) =>
            all.map((panel) => getComputedStyle(panel).backgroundColor),
          );
        expect(fills.filter((other) => other === fill)).toHaveLength(1);
        expect(
          await next
            .locator(
              ".phase-map__next, .phase-map__name a, .phase-map__figure, .phase-map__unit, .phase-map__documents",
            )
            .evaluateAll((all) =>
              all.map((part) => getComputedStyle(part).color),
            ),
        ).toEqual([ink, ink, ink, ink, ink]);
      });

      it("hangs each action that waits below its phase, and the action leads to its entries in the panel of what needs the reader", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const waiting = await Promise.all(
          names.map((name) =>
            allShown(phase(page, name).locator(".phase-map__wait")),
          ),
        );
        expect(waiting).toEqual([
          ["Answer 1 research question settling-questions"],
          ["Settle 1 decision settling-questions"],
          [
            "Apply 1 FIXME note revising-plan",
            "Apply 1 page correction revising-plan",
          ],
          ["Resolve 1 critique finding revising-plan"],
          [],
          ["Fix 1 failing criterion implementing-work-item"],
          [],
          [],
        ]);
        // A node stands below the panel of its phase, with its width.
        const plan = phase(page, "Plan");
        const panel = await box(plan.locator(".phase-map__panel"));
        const [upper = nowhere, lower = nowhere] = await boxes(
          plan.locator(".phase-map__wait"),
        );
        expect(upper.top).toBeGreaterThan(panel.bottom);
        expect(lower.top).toBeGreaterThan(upper.bottom);
        expect([upper.left, upper.right]).toEqual([panel.left, panel.right]);
        expect([lower.left, lower.right]).toEqual([panel.left, panel.right]);
        // An action is on the soft blue of the panel of what needs the
        // reader, and the fix of what fails on another fill, each with the
        // mark of its tone.
        const due = plan.locator(".phase-map__wait").first();
        const failing = phase(page, "Validation").locator(".phase-map__wait");
        const [blue] = await colors(due);
        const [red] = await colors(failing);
        const [head] = await colors(page.locator(".needs-panel__title"));
        expect(blue).toBe(head);
        expect(red).not.toBe(blue);
        expect(
          await due.locator(".status-mark").getAttribute("data-mark"),
        ).toBe("due");
        expect(
          await failing.locator(".status-mark").getAttribute("data-mark"),
        ).toBe("failing");

        // The link of a node brings the group of its entries below the
        // header.
        await failing
          .getByRole("link", {name: "Fix 1 failing criterion"})
          .click();
        const group = page.locator(".needs-list__group", {
          has: page.getByRole("heading", {name: "Fix 1 failing criterion"}),
        });
        const id = await group.getAttribute("id");
        expect(id).toMatch(/^needs-/);
        expect(new URL(page.url()).hash).toBe(`#${id ?? ""}`);
        const header = await box(page.locator(".site-header"));
        await expect
          .poll(async () => {
            const at = await box(group);
            return at.top;
          })
          .toBeLessThan(wide.height / 2);
        const at = await box(group);
        expect(at.top).toBeGreaterThanOrEqual(header.bottom);
      });

      it("is one compact column on a phone, below what needs the reader", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        const selected = await colors(
          page.locator('.sidebar-nav__link[aria-current="page"]'),
        );
        await page.setViewportSize(phone);
        // What needs the reader comes first on the screen and starts on the
        // first screen. In the page it follows the phases.
        const needs = await box(page.getByRole("region", {name: /^Needs you/}));
        const phases = await box(page.getByRole("region", {name: "Phases"}));
        expect(needs.top).toBeLessThan(phone.height);
        expect(needs.bottom).toBeLessThanOrEqual(phases.top);
        expect(await allShown(page.locator(".board > * h2"))).toEqual([
          "Phases",
          "Needs you 6",
          "Work",
          "Latest activity",
        ]);
        // One row for each phase: its mark, its name, its count, its bar
        // and the word of its status on one line.
        const panels = await boxes(page.locator(".phase-map__panel"));
        expect(new Set(panels.map((panel) => panel.left)).size).toBe(1);
        expect(new Set(panels.map((panel) => panel.right)).size).toBe(1);
        expect(panels.map((panel) => panel.top)).toEqual(
          rising(panels.map((panel) => panel.top)),
        );
        const work = phase(page, "Work").locator(".phase-map__panel");
        const row = await box(work);
        expect(row.bottom - row.top).toBeLessThan(48);
        const parts = await boxes(
          work.locator(
            ".status-mark, .phase-map__name a, .phase-map__figure, .meter__bar, .badge",
          ),
        );
        expect(parts).toHaveLength(5);
        expect(parts.map((part) => part.left)).toEqual(
          rising(parts.map((part) => part.left)),
        );
        expect(Math.min(...parts.map((part) => part.top))).toBeGreaterThan(
          row.top,
        );
        expect(Math.max(...parts.map((part) => part.bottom))).toBeLessThan(
          row.bottom,
        );
        // The unit and the documents take no room on the row, and stay in
        // the page for a screen reader.
        const quiet = work.locator(".phase-map__unit, .phase-map__documents");
        expect(await quiet.allTextContents()).toEqual([
          "work items",
          "4 documents",
        ]);
        const clipped = await boxes(quiet);
        expect(clipped.map((part) => part.right - part.left)).toEqual([1, 1]);
        // No arrow shows: a short line joins a row to the row above it.
        expect(
          await page
            .locator(".phase-map__arrow")
            .evaluateAll(
              (all) =>
                all.filter((arrow) => arrow.getClientRects().length > 0).length,
            ),
        ).toBe(0);
        expect(
          await page
            .locator(".phase-map__phase")
            .evaluateAll((all) =>
              all.map(
                (item) => getComputedStyle(item, "::before").content !== "none",
              ),
            ),
        ).toEqual([false, true, true, true, true, true, true, true]);
        // The row of the next action keeps the strong fill and its words,
        // and an action that waits stands below its row.
        const next = page.locator(".phase-map__phase[data-next]");
        expect(await shown(next.locator(".phase-map__next"))).toBe(
          "NEXT ACTION",
        );
        expect(await colors(next.locator(".phase-map__panel"))).toEqual(
          selected,
        );
        const strong = await box(next.locator(".phase-map__panel"));
        const wait = await box(next.locator(".phase-map__wait"));
        expect(wait.top).toBeGreaterThanOrEqual(strong.bottom);
        // The figures follow the map.
        const map = await box(page.locator(".phase-map"));
        const band = await box(page.locator(".stat-group--band"));
        expect(band.top).toBeGreaterThanOrEqual(map.bottom);
        expect(await sideways(page)).toBe(0);
        await audit(page, `the overview on a phone, ${scheme}`);
      });
    });
  },
);
