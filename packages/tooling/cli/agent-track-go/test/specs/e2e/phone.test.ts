import {join} from "node:path";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  audit,
  crawl,
  fixtures,
  harness,
  liveUpdates,
  pages,
  visit,
  type Session,
} from "./support/viewer.js";

// loyalty-points has a work package, an accepted criterion, a log and a
// flow with a folded package, so it holds every kind of page.
const bundle = join(fixtures, "loyalty-points");
const width = 320;

describe.each(["light", "dark"] as const)(
  "the workflow viewer on a phone in %s mode",
  (scheme) => {
    const viewers = harness();
    let session: Session;

    beforeAll(async () => {
      await viewers.start("agent-track-phone-");
      session = await viewers.open(bundle, scheme, {phone: true});
    });
    afterAll(async () => {
      await session.close();
      await viewers.stop();
    });

    it("fits every page in the width of the screen", crawl, async () => {
      const {page, viewer} = session;
      const all = await pages(page, viewer.base);
      expect(all.length).toBeGreaterThan(15);
      for (const path of all) {
        await visit(page, viewer.base + path, path);
        const scroll = await page.evaluate(
          () => document.documentElement.scrollWidth,
        );
        expect(scroll, path).toBeLessThanOrEqual(width);
      }
    });

    it("meets WCAG 2.2 AA on the pages with tables, tracks and controls", async () => {
      const {page, viewer} = session;
      for (const path of ["/", "/work/", "/work/points-api-r2xk", "/flow/"]) {
        await visit(page, viewer.base + path, path);
        await audit(page, `${path} at ${String(width)}px`);
      }
    });

    it("keeps the header to one row with the pause button as an icon", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/work/points-api-r2xk", "item");
      const pause = page.getByRole("button", {name: liveUpdates});
      const box = await pause.boundingBox();
      const brand = await page
        .getByRole("link", {name: "Loyalty points", exact: true})
        .first()
        .boundingBox();
      expect(box?.width).toBe(44);
      expect(box?.height).toBe(44);
      expect(
        brand &&
          box &&
          Math.abs(brand.y + brand.height / 2 - (box.y + box.height / 2)),
      ).toBeLessThan(4);
      await pause.click();
      expect(await pause.innerText()).toBe("Resume live updates");
      await pause.click();
    });

    it("stacks the row of a list of work items and names a cell without a head", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/verdicts/", "verdicts");
      const row = page.getByRole("row").filter({
        has: page.getByRole("link", {name: "Points API", exact: true}),
      });
      expect(await row.count()).toBe(1);
      expect(await row.innerText()).toMatch(/^accepted\s+Points API/);
      const cells = await row.locator("td, th").evaluateAll((all) =>
        all.map((c) => ({
          label: getComputedStyle(c, "::before").content,
          top: c.getBoundingClientRect().top,
          bottom: c.getBoundingClientRect().bottom,
          right: c.getBoundingClientRect().right,
        })),
      );
      // No tree check ran, so a row has no cell for one.
      expect(cells).toHaveLength(4);
      const [proof, item, criteria, verdict] = cells;
      // The criteria stand beside the proof and say what they are. The
      // other cells stand under each other.
      expect(criteria?.label).toBe('"Criteria"');
      expect(criteria?.top).toBeLessThan(item?.top ?? 0);
      expect(item?.top).toBeGreaterThanOrEqual(proof?.bottom ?? Infinity);
      expect(verdict?.top).toBeGreaterThanOrEqual(item?.bottom ?? Infinity);
      for (const cell of cells) {
        expect(cell.right).toBeLessThanOrEqual(width);
      }
    });

    it("names the three steps in each row of the work items, with room between their words", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/work/", "work");
      const rows = page.locator(".work-list__row");
      expect(await rows.count()).toBeGreaterThan(0);
      for (const row of await rows.all()) {
        const steps = await row.getByRole("listitem").evaluateAll((all) =>
          all.map((step) => {
            const name = step.querySelector("[aria-hidden='true']");
            const words = [...step.querySelectorAll("span")].filter(
              (span) =>
                span.getClientRects().length > 0 &&
                span.getBoundingClientRect().width > 1,
            );
            return {
              name: name?.textContent ?? "",
              shown: (name?.getClientRects().length ?? 0) > 0,
              left: step.getBoundingClientRect().left,
              right: Math.max(
                ...words.map((word) => word.getBoundingClientRect().right),
              ),
            };
          }),
        );
        expect(steps.map((step) => step.name)).toEqual([
          "Implement",
          "Validate",
          "Deliver",
        ]);
        expect(steps.every((step) => step.shown)).toBe(true);
        for (const [at, step] of steps.slice(0, -1).entries()) {
          expect(
            (steps[at + 1]?.left ?? 0) - step.right,
          ).toBeGreaterThanOrEqual(8);
        }
        expect(steps.at(-1)?.right).toBeLessThanOrEqual(width);
      }
    });

    it("shows the facts of a criterion under its sentence", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/work/points-api-r2xk", "item");
      const entry = page
        .getByRole("listitem")
        .filter({has: page.getByText("c2", {exact: true})});
      expect(await entry.count()).toBe(1);
      const text = await entry.innerText();
      expect(text).toMatch(/^accepted\s+c2/);
      expect(text).toMatch(/Verification\s+Run the load test\./);
      const right = await entry.evaluate(
        (e) => e.getBoundingClientRect().right,
      );
      expect(right).toBeLessThanOrEqual(width);
    });

    it("wraps the opened controls, key and list of the flow in the width of the screen", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/flow/", "flow");
      const phases = page.getByRole("list", {name: "Phases"});
      expect(await phases.isVisible()).toBe(false);
      await page.$$eval("main details", (all) => {
        for (const details of all) (details as HTMLDetailsElement).open = true;
      });
      const size = await phases.evaluate((l) => ({
        lines: new Set(
          [...l.children].map((item) => item.getBoundingClientRect().top),
        ).size,
        scroll: l.scrollWidth,
        client: l.clientWidth,
      }));
      expect(size.lines).toBeGreaterThan(1);
      expect(size.scroll).toBeLessThanOrEqual(size.client);
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBeLessThanOrEqual(width);
      await audit(page, `the opened flow at ${String(width)}px`);
    });

    it("gives every link of a list or a track a target of 24px at least", async () => {
      const {page, viewer} = session;
      const small: string[] = [];
      for (const path of [
        "/",
        "/work/",
        "/work/points-api-r2xk",
        "/verdicts/",
        "/deliveries/",
        "/flow/",
        "/log/",
        "/decisions/",
        "/plan",
      ]) {
        await visit(page, viewer.base + path, path);
        // The controls and the list of the flow are in closed disclosures.
        await page.$$eval(".flow-graph__view, .flow-list", (all) => {
          for (const details of all)
            (details as HTMLDetailsElement).open = true;
        });
        small.push(
          ...(
            await page.$$eval(
              ".breadcrumb__link, .step-track__link, .work-list__title, .work-list__action, .work-list__cell--verdict a, .work-list__doc a, .title-list__item a, .flow-list__action, .flow-controls__link, .flow-phases__link, .phase-map__name a, .phase-map__action a, .page-section__action, .meter__label a, .needs-list__link a, .item-list__main a, .activity-list__target a, .facts__value a, .flow-graph__column-link, .flow-graph__cluster-link, .record-list__cell a, .bar-list__label a, .record-summary a, .open-decision a, .page-head__meta a, .sequence__link, .nav-toggle, .record-group__head, .record-foot__top a",
              (links) =>
                links
                  .filter((a) => a.getBoundingClientRect().height < 24)
                  .map((a) => a.textContent?.trim() ?? ""),
            )
          ).map((name) => `${path}: ${name}`),
        );
      }
      expect(small).toEqual([]);
    });
  },
);
