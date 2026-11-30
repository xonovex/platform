import {readFile, writeFile} from "node:fs/promises";
import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {codePlace, lengthen} from "./support/long-bundle.js";
import {
  audit,
  fixtures,
  harness,
  settled,
  sideways,
  type Session,
} from "./support/viewer.js";

// The long bundle has more boxes than a window is high when every group of
// its flow is unfolded, and its drawing has another layout for each width
// that the page prepares.
const unfolded = "/flow/?fold=none";
const focus = "/flow/?focus=work/refund-report-x4dn";
// Refund API has documents on both sides of its path.
const between = "/flow/?focus=work/refund-api-k3ne";
const refundReport = "flow-work/refund-report-x4dn";
const height = 720;

/** Opens the page at the width and expects it to answer. */
async function go(page: Page, url: string, width: number): Promise<void> {
  await page.setViewportSize({width, height});
  const response = await page.goto(url);
  expect(response?.status(), url).toBe(200);
}

/** The scroll box of the drawing that the window shows. */
function canvas(page: Page): Locator {
  return page.getByRole("region", {name: /^Flow of the documents\./});
}

/** The row of column heads of the drawing that the window shows. */
function heads(page: Page): Locator {
  return canvas(page).getByRole("group", {name: "Phases", exact: true});
}

function list(page: Page): Locator {
  return page.getByRole("group", {name: "Documents and links in this view"});
}

/** The widths that the layout of the shown drawing serves. */
function sheets(page: Page): Promise<(string | null)[]> {
  return page
    .locator("[data-widths]")
    .evaluateAll((all) =>
      all
        .filter((sheet) => sheet.checkVisibility())
        .map((sheet) => sheet.getAttribute("data-widths")),
    );
}

interface Drawn {
  /** The width of the drawing on the screen. */
  width: number;
  /** The least size of a text of the drawing on the screen. */
  text: number;
  /** The width of a box on the screen. */
  box: number;
  /** How far the drawing reaches past its scroll box. */
  over: number;
}

/** The sizes of the drawing that the window shows. */
function drawn(page: Page): Promise<Drawn> {
  return canvas(page).evaluate((region) => {
    const drawing = region.querySelector("svg[data-neighbors]");
    if (!(drawing instanceof SVGSVGElement)) throw new Error("no drawing");
    const width = drawing.getBoundingClientRect().width;
    const scale = width / drawing.viewBox.baseVal.width;
    const sizes = [...drawing.querySelectorAll("text")].map(
      (text) => Number.parseFloat(getComputedStyle(text).fontSize) * scale,
    );
    const box = drawing.querySelector("[data-box] rect:last-of-type");
    return {
      width,
      text: Math.min(...sizes),
      box: box?.getBoundingClientRect().width ?? 0,
      over: region.scrollWidth - region.clientWidth,
    };
  });
}

/** The left edge, the right edge and the width of the element. */
const edges = (
  element: Locator,
): Promise<{left: number; right: number; width: number}> =>
  element.evaluate((node) => {
    const box = node.getBoundingClientRect();
    return {
      left: Math.round(box.left),
      right: Math.round(box.right),
      width: Math.round(box.width),
    };
  });

const top = (element: Locator): Promise<number> =>
  element.evaluate((node) => Math.round(node.getBoundingClientRect().top));

const bottom = (element: Locator): Promise<number> =>
  element.evaluate((node) => Math.round(node.getBoundingClientRect().bottom));

const viewers = harness();
let bundle: string;

beforeAll(async () => {
  await viewers.start("agent-track-flow-size-");
  bundle = await viewers.copy(join(fixtures, "order-refunds"));
  await lengthen(bundle);
});
afterAll(async () => {
  await viewers.stop();
});

for (const javaScript of [true, false]) {
  describe(`the size of the flow with JavaScript ${javaScript ? "on" : "off"}`, () => {
    let session: Session;

    beforeAll(async () => {
      session = await viewers.open(bundle, "light", {javaScript});
    });
    afterAll(async () => {
      await session.close();
    });

    it("gives a wide window more of the drawing, with text of 12px at least", async () => {
      const {page, viewer} = session;
      const sizes: Drawn[] = [];
      for (const [width, sheet] of [
        [1280, "1212"],
        [1600, "1520"],
        [1920, "1840"],
      ] as const) {
        await go(page, viewer.base + unfolded, width);
        expect(await sheets(page), String(width)).toEqual([sheet]);
        const size = await drawn(page);
        sizes.push(size);
        // The drawing has the width of its card, and nothing of it is cut.
        expect(size.width, String(width)).toBeGreaterThan(width - 80);
        expect(size.over, String(width)).toBe(0);
        expect(size.text, String(width)).toBeGreaterThanOrEqual(12);
        expect(await sideways(page), String(width)).toBe(0);
        // The header, the head of the page and the card of the drawing
        // start and end at one line, and the lead keeps a line length
        // that reads well.
        const [toggle, title, lead, card, mode] = await Promise.all(
          [
            page.getByRole("button", {name: "Navigation"}),
            page.getByRole("heading", {level: 1}),
            page.locator("main > .page-band header p").last(),
            page.getByRole("figure"),
            page.getByRole("button", {name: /^(Dark|Light) mode$/}),
          ].map((part) => edges(part)),
        );
        expect(title?.left, String(width)).toBe(card?.left);
        expect(toggle?.left, String(width)).toBe(card?.left);
        expect(lead?.left, String(width)).toBe(card?.left);
        expect(mode?.right, String(width)).toBe(card?.right);
        // The page keeps the gutter of the scrollbar free at its end.
        const room = await page.evaluate(
          () => document.body.getBoundingClientRect().width,
        );
        expect(card?.width, String(width)).toBe(room - 48);
        expect(lead?.width, String(width)).toBeLessThanOrEqual(46 * 16);
      }
      // A page of text keeps the container of the design system, from the
      // rail on, and the header keeps the width of the window.
      await go(page, viewer.base + "/", 1920);
      const [rail, content, tools] = await Promise.all(
        [
          page.getByRole("navigation", {name: "Pages of this change"}),
          page.locator(".layout__body > *").first(),
          page.getByRole("button", {name: /^(Dark|Light) mode$/}),
        ].map((part) => edges(part)),
      );
      const room = await page.evaluate(
        () => document.body.getBoundingClientRect().width,
      );
      expect(content?.width).toBe(1280);
      expect(content?.left).toBe((rail?.right ?? 0) + 32);
      expect(tools?.right).toBe(room - 24);
      // A wider window gives each box more room for its title.
      expect(sizes[1]?.box).toBeGreaterThan((sizes[0]?.box ?? 0) + 20);
      expect(sizes[2]?.box).toBeGreaterThan((sizes[1]?.box ?? 0) + 20);
      if (javaScript) await audit(page, "the unfolded flow at 1920px");
    });

    it("grows a small drawing by half at most", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + focus, 1920);
      const size = await drawn(page);
      expect(size.text).toBe(18);
      expect(size.over).toBe(0);
      // The drawing stands in the middle of its card.
      const [figure, region] = await Promise.all(
        [page.getByRole("figure"), canvas(page)].map((part) =>
          part.evaluate((node) => {
            const box = node.getBoundingClientRect();
            return Math.round(box.left + box.width / 2);
          }),
        ),
      );
      expect(region).toBe(figure);
    });

    it("keeps the column heads below the header while the page scrolls a drawing that fits", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + unfolded, 1280);
      const header = page.getByRole("banner");
      const strip = heads(page);
      expect(await top(strip)).toBeGreaterThan(await bottom(header));
      await canvas(page).evaluate((region) => {
        scrollBy(0, region.getBoundingClientRect().top + 600);
      });
      expect(await top(strip)).toBe(await bottom(header));
      // The heads keep their links, and the boxes pass below them.
      const fold = strip.getByRole("link", {name: "Fold Decisions"});
      expect(
        await fold.evaluate((link) => {
          const box = link.getBoundingClientRect();
          const at = document.elementFromPoint(
            box.left + box.width / 2,
            box.top + box.height / 2,
          );
          return link.contains(at);
        }),
      ).toBe(true);
      // The heads leave with the end of the drawing. The open list gives
      // the page the height for that.
      if ((await list(page).getAttribute("open")) === null) {
        await list(page).locator("> summary").click();
        await settled(list(page));
      }
      await list(page).evaluate((node) => {
        scrollBy(0, node.getBoundingClientRect().top);
      });
      expect(await bottom(strip)).toBeLessThanOrEqual(await bottom(header));
    });

    it("keeps the column heads at the top of the scroll box of a drawing that does not fit", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + unfolded, 800);
      const region = canvas(page);
      const strip = heads(page);
      const size = await region.evaluate((node) => ({
        down: node.scrollHeight - node.clientHeight,
        right: node.scrollWidth - node.clientWidth,
        height: node.getBoundingClientRect().height,
      }));
      expect(size.down).toBeGreaterThan(300);
      expect(size.right).toBeGreaterThan(300);
      // The scroll box is not higher than the window, so the reader has the
      // heads and the scroll bar of the drawing in view together.
      expect(size.height).toBeLessThanOrEqual(height);
      const left = (element: Locator): Promise<number> =>
        element.evaluate((node) =>
          Math.round(node.getBoundingClientRect().left),
        );
      const start = {top: await top(strip), left: await left(strip)};
      await region.evaluate((node) => {
        node.scrollBy(200, 300);
      });
      // The heads stay at the top and move sideways with their columns.
      expect(await top(strip)).toBe(start.top);
      expect(await left(strip)).toBe(start.left - 200);
      expect(await sideways(page)).toBe(0);
    });

    it("puts the open list of links before the drawing on a phone", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/", 390);
      const links = list(page);
      expect(await links.getAttribute("open")).not.toBeNull();
      expect(await bottom(links)).toBeLessThanOrEqual(await top(canvas(page)));
      // The list names the phase and the state of each document.
      expect(
        await links.getByRole("heading", {level: 3}).allInnerTexts(),
      ).toContain("Decisions");
      expect(await links.getByText("settled").first().isVisible()).toBe(true);
      // The drawing stays below the list, in its scroll box.
      const size = await drawn(page);
      expect(size.text).toBe(12);
      expect(size.over).toBeGreaterThan(300);
      expect(await sideways(page)).toBe(0);
      if (javaScript) await audit(page, "the flow at 390px");

      // In a wide window the drawing comes first.
      await go(page, viewer.base + "/flow/", 1280);
      expect(await top(list(page))).toBeGreaterThanOrEqual(
        await bottom(canvas(page)),
      );
    });

    it("wraps a place in the code inside its row of the list on a phone", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + unfolded, 390);
      // The row of the link, not the row of the document around it.
      const row = list(page)
        .getByRole("listitem")
        .filter({
          hasText: /^Leads to Notes for refund-api-k3ne: used in code; /,
        });
      expect(await row.innerText()).toContain(codePlace);
      // The text of the row is the lines that the browser breaks it into.
      const lines = await row.evaluate((item) => {
        const text = document.createRange();
        text.selectNodeContents(item);
        const box = item.getBoundingClientRect();
        const all = [...text.getClientRects()];
        return {
          tops: new Set(all.map((line) => Math.round(line.top))).size,
          over: Math.max(...all.map((line) => line.right)) - box.right,
          right: box.right,
        };
      });
      expect(lines.tops).toBeGreaterThan(2);
      expect(lines.over).toBeLessThanOrEqual(0);
      expect(lines.right).toBeLessThanOrEqual(390);
      expect(await sideways(page)).toBe(0);
    });

    it("lists what leads to the focus and what follows from it before the drawing on a phone", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + between, 390);
      const before = page.getByRole("region", {name: "Leads to it"});
      const after = page.getByRole("region", {name: "Follows from it"});
      expect(await before.getByRole("listitem").count()).toBeGreaterThan(0);
      expect(await after.getByRole("listitem").count()).toBeGreaterThan(0);
      // Each document of a side has its link, its state and its focus view.
      const first = before.getByRole("listitem").first();
      expect(await first.getByRole("link").count()).toBe(2);
      expect(await first.getByRole("link", {name: /^Focus on /}).count()).toBe(
        1,
      );
      expect(await top(before)).toBeLessThan(await top(after));
      expect(await bottom(after)).toBeLessThanOrEqual(await top(canvas(page)));
      expect(await sideways(page)).toBe(0);
      if (javaScript) await audit(page, "the focus view at 390px");

      // A wide window shows the sides in the drawing only.
      await go(page, viewer.base + between, 1280);
      expect(await before.count()).toBe(0);
      expect(await after.count()).toBe(0);
    });

    it("brings the box that the address names into view in the first layout", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + unfolded + "#" + refundReport, 1280);
      const box = page.locator(`[id="${refundReport}"]`);
      const place = await box.boundingBox();
      expect(place?.y).toBeGreaterThanOrEqual(await bottom(heads(page)));
      expect((place?.y ?? 0) + (place?.height ?? 0)).toBeLessThanOrEqual(
        height,
      );
    });
  });
}

describe.each(["light", "dark"] as const)(
  "the neighbors of a box of the flow in %s mode",
  (scheme) => {
    let session: Session;
    let loyalty: string;

    beforeAll(async () => {
      loyalty = await viewers.copy(join(fixtures, "loyalty-points"));
      session = await viewers.open(loyalty, scheme);
    });
    afterAll(async () => {
      await session.close();
    });

    // The name of a box holds its kind, its title, its words and its action.
    const boxName = /^[A-Z][^:.]*: (.+?)\. /;

    /** The name of each box of the drawing with the mark, in its order. */
    const near = (page: Page): Promise<string[]> =>
      canvas(page).evaluate((region) =>
        [...region.querySelectorAll("[data-box][data-near]")].map(
          (box) => box.querySelector("title")?.textContent ?? "",
        ),
      );

    /** The width of the border of each box and of each line, by its mark. */
    const widths = (page: Page): Promise<Record<string, string[]>> =>
      canvas(page).evaluate((region) => {
        const of = (selector: string): string[] => [
          ...new Set(
            [...region.querySelectorAll(selector)].map(
              (shape) => getComputedStyle(shape).strokeWidth,
            ),
          ),
        ];
        return {
          nearLines: of("[data-from][data-near] path"),
          restLines: of("[data-from]:not([data-near]) path"),
          nearBoxes: of("[data-box][data-near]:not(:focus) rect:last-of-type"),
          restBoxes: of("[data-box]:not([data-near]) rect:last-of-type"),
        };
      });

    /** Moves the focus with the Tab key until it is on the box. */
    const tabTo = async (page: Page, box: Locator): Promise<void> => {
      await canvas(page).focus();
      for (let i = 0; i < 40; i++) {
        await page.keyboard.press("Tab");
        if (await box.evaluate((node) => node === document.activeElement)) {
          return;
        }
      }
      throw new Error("the Tab key does not reach the box");
    };

    it("lets the box with the focus of the keyboard stand out with its lines and their other ends", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/", 1280);
      expect(await near(page)).toEqual([]);
      const lines = canvas(page).locator("[data-from]");
      const all = await lines.count();
      // The decision applies to Points API, and the drawing has two lines
      // more, from Points API to its notes and to its verdict.
      const box = canvas(page).getByRole("link", {
        name: /^Decision: The slow points API ships as it is\./,
      });
      await tabTo(page, box);
      const names = await near(page);
      expect(names.map((name) => boxName.exec(name)?.[1])).toEqual([
        "The slow points API ships as it is",
        "Points API",
      ]);
      const marked = canvas(page).locator("[data-from][data-near]");
      expect(await marked.count()).toBe(1);
      expect(all).toBe(3);
      // The mark is the width of a line and of a border, not a color alone.
      expect(await widths(page)).toEqual({
        nearLines: ["2.5px"],
        restLines: ["1px"],
        nearBoxes: ["2px"],
        restBoxes: ["1px"],
      });
      await audit(page, `the neighbors of a box, ${scheme}`);

      // The next box takes the mark, and no box keeps it without the focus.
      await page.keyboard.press("Tab");
      expect(await near(page)).not.toEqual(names);
      await canvas(page).focus();
      expect(await near(page)).toEqual([]);
      expect(await marked.count()).toBe(0);
    });

    it("lets the box below the pointer stand out, and not the box that a finger touches", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/", 1280);
      const box = canvas(page).getByRole("link", {
        name: /^Work item: Points API\./,
      });
      await box.hover();
      expect(await near(page)).toHaveLength(4);
      expect(await canvas(page).locator("[data-from][data-near]").count()).toBe(
        3,
      );
      await page.getByRole("heading", {level: 1}).hover();
      expect(await near(page)).toEqual([]);
      await box.dispatchEvent("pointerover", {pointerType: "touch"});
      expect(await near(page)).toEqual([]);
    });

    it("marks the neighbors again after an update of the page", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/", 1280);
      const decision = canvas(page).getByRole("link", {
        name: /^Decision: The slow points API ships as it is\./,
      });
      await tabTo(page, decision);
      const names = await near(page);
      expect(names).toHaveLength(2);
      // The update brings the boxes and the lines as the server draws them,
      // without a mark.
      const help = join(loyalty, "work", "points-help-w3ms.md");
      await writeFile(
        help,
        (await readFile(help, "utf8")).replace(
          "title: Points help page",
          "title: Points help text",
        ),
      );
      await canvas(page)
        .getByRole("link", {name: /^Work item: Points help text\./})
        .waitFor();
      expect(await near(page)).toEqual(names);
      expect(await canvas(page).locator("[data-from][data-near]").count()).toBe(
        1,
      );
    });
  },
);

describe("a link to a box of a wide layout of the flow", () => {
  let session: Session;

  beforeAll(async () => {
    session = await viewers.open(bundle, "light");
  });
  afterAll(async () => {
    await session.close();
  });

  /** The copy of the box that the window shows. */
  const shown = (page: Page): Locator =>
    canvas(page).locator(
      `[id="${refundReport}"], [data-twin="${refundReport}"]`,
    );

  it("brings the copy of the box that the window shows into view", async () => {
    const {page, viewer} = session;
    await go(page, viewer.base + unfolded + "#" + refundReport, 1920);
    expect(await sheets(page)).toEqual(["1840"]);
    const box = shown(page);
    expect(await box.getAttribute("id")).not.toBe(refundReport);
    await expect
      .poll(async () => (await box.boundingBox())?.y ?? -1)
      .toBeGreaterThanOrEqual(await bottom(page.getByRole("banner")));
    const place = await box.boundingBox();
    expect((place?.y ?? 0) + (place?.height ?? 0)).toBeLessThanOrEqual(height);
  });

  it("moves the focus to the copy of the box that a link to another view names", async () => {
    const {page, viewer} = session;
    await go(page, viewer.base + unfolded, 1920);
    // The list starts closed in a wide window.
    await list(page).locator("> summary").click();
    await settled(list(page));
    const focusLink = list(page).getByRole("link", {
      name: "Focus on Refund report",
    });
    await focusLink.focus();
    await page.keyboard.press("Enter");
    await page.waitForURL(/focus=work\/refund-report-x4dn#/);
    const box = shown(page);
    await expect
      .poll(() => box.evaluate((node) => document.activeElement === node))
      .toBe(true);
    const place = await box.boundingBox();
    expect(place?.y).toBeGreaterThanOrEqual(0);
    expect((place?.y ?? 0) + (place?.height ?? 0)).toBeLessThanOrEqual(height);
  });
});
