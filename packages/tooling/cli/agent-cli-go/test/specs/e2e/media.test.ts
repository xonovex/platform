import {join} from "node:path";
import type {Page} from "playwright-core";
import {afterAll, beforeAll, beforeEach, describe, expect, it} from "vitest";
import {lengthen} from "./support/long-bundle.js";
import {
  audit,
  crawl,
  fixtures,
  harness,
  sideways,
  visit,
  type Scheme,
  type Session,
} from "./support/viewer.js";

const wide = {width: 1280, height: 720};
// The width of an upright A4 page between the margins of the print styles.
const paper = {width: 673, height: 900};

const item = "/work/refund-api-k3ne";
// The pages that show every kind of mark, bar and graph.
const graphic = ["/", "/work/", item, "/log/", "/flow/", "/flow/?fold=all"];

interface Reveal {
  transition: boolean;
  animated: string[];
  open: string[];
}

/**
 * Records, for each page that the session shows, whether the browser shows
 * it with a view transition, the parts that the transition animates, and the
 * disclosures that are open at that first frame.
 */
async function record(page: Page): Promise<void> {
  await page.addInitScript(() => {
    addEventListener("pagereveal", (event) => {
      const reveal: Reveal = {
        transition: event.viewTransition !== null,
        animated: [],
        open: [...document.querySelectorAll("details[open]")].map(
          (details) => details.id,
        ),
      };
      (globalThis as {reveal?: Reveal}).reveal = reveal;
      void event.viewTransition?.ready.then(() => {
        reveal.animated = document
          .getAnimations()
          .map((animation) =>
            animation.effect instanceof KeyframeEffect
              ? (animation.effect.pseudoElement ?? "")
              : "",
          );
      });
    });
  });
}

const reveal = (page: Page): Promise<Reveal | undefined> =>
  page.evaluate(() => (globalThis as {reveal?: Reveal}).reveal);

/** The seconds of the longest transition of the element or of its part. */
const transition = (
  page: Page,
  selector: string,
  pseudo?: string,
): Promise<number> =>
  page.evaluate(
    ([selector, pseudo]) => {
      const element = document.querySelector(selector ?? "");
      if (!element) throw new Error(`no ${selector ?? ""}`);
      return Math.max(
        ...getComputedStyle(element, pseudo)
          .transitionDuration.split(",")
          .map((duration) => Number.parseFloat(duration)),
      );
    },
    [selector, pseudo] as const,
  );

/** The colors of the forced palette, as the browser computes them. */
const palette = (page: Page): Promise<Record<string, string>> =>
  page.evaluate(() => {
    const probe = document.createElement("span");
    document.body.append(probe);
    const colors: Record<string, string> = {};
    for (const name of ["Canvas", "CanvasText", "LinkText", "Highlight"]) {
      probe.style.color = name;
      colors[name] = getComputedStyle(probe).color;
    }
    probe.remove();
    return colors;
  });

/**
 * The marks, bars, lines and boxes of the page that have no boundary in a
 * color of the forced palette: an empty list when each of them is readable
 * on the color of the page.
 */
const unbounded = (page: Page): Promise<string[]> =>
  page.evaluate(() => {
    const probe = document.createElement("span");
    document.body.append(probe);
    const system = (name: string): string => {
      probe.style.color = name;
      return getComputedStyle(probe).color;
    };
    const canvas = system("Canvas");
    const ink = [system("CanvasText"), system("LinkText")];
    const fills = [canvas, ...ink, system("Highlight"), system("GrayText")];
    probe.remove();
    /** The color of the nearest fill behind the element. */
    const ground = (element: Element): string => {
      for (let at = element.parentElement; at; at = at.parentElement) {
        const fill = getComputedStyle(at).backgroundColor;
        if (fill !== "rgba(0, 0, 0, 0)") return fill;
      }
      return canvas;
    };
    const faults: string[] = [];
    const each = (
      selector: string,
      check: (style: CSSStyleDeclaration, element: Element) => boolean,
      pseudo?: string,
    ): void => {
      for (const element of document.querySelectorAll(selector)) {
        if (!check(getComputedStyle(element, pseudo), element)) {
          faults.push(`${selector}${pseudo ?? ""}`);
        }
      }
    };
    // A fill of a bar has an outline of ink and a fill of the palette.
    each(
      ".meter__fill, .flow-graph__share, .level__step",
      (style) =>
        ink.includes(style.stroke) &&
        Number.parseFloat(style.strokeWidth) >= 1 &&
        fills.includes(style.fill),
    );
    // A mark draws in ink, or in the page color on the fill of the page shown.
    each(".status-mark", (style) => [...ink, canvas].includes(style.color));
    each(
      ".result-pips__pip, .meter__swatch, .badge",
      (style, element) =>
        Number.parseFloat(style.borderTopWidth) >= 1 &&
        style.borderTopStyle === "solid" &&
        style.borderTopColor !== ground(element),
    );
    // The line between two steps is a fill of ink, or it is not drawn.
    each(
      ".pipeline__marker, .sidebar-nav__list--phases .sidebar-nav__item:not(:last-child)",
      (style) =>
        style.content === "none" ||
        style.display === "none" ||
        style.backgroundColor === "rgba(0, 0, 0, 0)" ||
        ink.includes(style.backgroundColor),
      "::after",
    );
    each(
      ".flow-graph__box, .dependency-graph__box, .flow-legend__swatch",
      (style) => ink.includes(style.stroke) && style.fill === canvas,
    );
    each(
      ".flow-graph__edge, .dependency-graph__edge, .flow-legend__line",
      (style) => ink.includes(style.stroke),
    );
    each(
      ".flow-graph__title, .flow-graph__state, .dependency-graph__title, .dependency-graph__state",
      (style) => ink.includes(style.fill),
    );
    return [...new Set(faults)];
  });

/** The parts of the page that the reader sees, by selector. */
const shown = (page: Page, selectors: string[]): Promise<string[]> =>
  page.evaluate(
    (selectors) =>
      selectors.filter((selector) =>
        [...document.querySelectorAll(selector)].some((element) =>
          element.checkVisibility(),
        ),
      ),
    selectors,
  );

/** The width of the page and the end of the last control of the header. */
const frame = (page: Page): Promise<{width: number; end: number}> =>
  page.evaluate(() => ({
    width: document.body.getBoundingClientRect().width,
    end:
      document.querySelector("[data-live-pause]")?.getBoundingClientRect()
        .right ?? -1,
  }));

describe("the workflow viewer under the preferences of the reader and on paper", () => {
  const viewers = harness();
  let session: Session;
  let moving: Session;

  beforeAll(async () => {
    await viewers.start("agent-cli-media-", {scrollbars: true});
    // The long bundle has a filter above its decisions.
    const long = await viewers.copy(join(fixtures, "order-refunds"));
    await lengthen(long);
    session = await viewers.open(long, "light");
    moving = await viewers.open(join(fixtures, "order-refunds"), "light");
    await record(moving.page);
  });
  // Each specification starts from a wide window with no preference set.
  beforeEach(async () => {
    for (const {page} of [session, moving]) {
      await page.setViewportSize(wide);
      await page.emulateMedia({
        media: null,
        colorScheme: null,
        reducedMotion: null,
        forcedColors: null,
        contrast: null,
      });
    }
  });
  afterAll(async () => {
    await session.close();
    await moving.close();
    await viewers.stop();
  });

  describe("with motion", () => {
    it("fades the content of the next page in and holds the header, the navigation and the footer still", async () => {
      const {page, viewer} = moving;
      await page.emulateMedia({reducedMotion: "no-preference"});
      await visit(page, viewer.base + "/work/", "work");
      await page.locator('.sidebar-nav a[href="/decisions/"]').click();
      await page.waitForURL("**/decisions/");
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      await expect
        .poll(async () => (await reveal(page))?.animated.length)
        .toBeGreaterThan(0);
      const shownWith = await reveal(page);
      expect(shownWith?.transition).toBe(true);
      // Only the page as a whole animates: no named part has an animation.
      expect(
        shownWith?.animated.filter((part) => !part.endsWith("(root)")),
      ).toEqual([]);
      // The transition ends and leaves the page as it is.
      await expect
        .poll(() => page.evaluate(() => document.getAnimations().length))
        .toBe(0);
      await expect(
        page.getByRole("heading", {level: 1}).textContent(),
      ).resolves.toBe("Decisions");
    });

    it("shows a disclosure that the reader opened as open in the first frame of a return", async () => {
      const {page, viewer} = moving;
      await page.emulateMedia({reducedMotion: "no-preference"});
      await visit(page, viewer.base + item, item);
      await page.locator("#trace > summary").click();
      await page.locator('.sidebar-nav a[href="/work/"]').click();
      await page.waitForURL("**/work/");
      await page.locator(`.work-list__title[href="${item}"]`).click();
      await page.waitForURL("**" + item);
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      const back = await reveal(page);
      expect(back?.transition).toBe(true);
      expect(back?.open).toContain("trace");
      // The browser goes back and forward through the transition too.
      await page.goBack();
      await page.waitForURL("**/work/");
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      await page.goForward();
      await page.waitForURL("**" + item);
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      expect((await reveal(page))?.open).toContain("trace");
    });

    it("brings the row of a link with a fragment into view below the header", async () => {
      const {page, viewer} = moving;
      await page.setViewportSize({width: 1280, height: 400});
      await page.emulateMedia({reducedMotion: "no-preference"});
      await visit(page, viewer.base + "/", "overview");
      const link = page
        .locator('.layout__main a[href*="#"]:not([href^="#"])')
        .first();
      const href = (await link.getAttribute("href")) ?? "";
      await link.click();
      await page.waitForURL("**" + href);
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      expect((await reveal(page))?.transition).toBe(true);
      const place = await page.evaluate(() => {
        const target = document.querySelector(":target");
        const header = document.querySelector("[data-site-header]");
        return {
          top: target?.getBoundingClientRect().top ?? -1,
          header: header?.getBoundingClientRect().bottom ?? 0,
          height: innerHeight,
        };
      });
      expect(place.top).toBeGreaterThanOrEqual(place.header);
      expect(place.top).toBeLessThan(place.height);
    });

    it("grows a disclosure that the reader opens, and changes one at once that a script opens or the reader closes", async () => {
      const {page, viewer} = moving;
      await page.emulateMedia({reducedMotion: "no-preference"});
      await visit(page, viewer.base + item, item);
      /** The height of the content of the disclosure, and whether it shows. */
      const content = (id: string): Promise<{height: number; shown: boolean}> =>
        page.evaluate((id) => {
          const details = document.querySelector(`#${id}`);
          if (!details) throw new Error(`no ${id}`);
          return {
            height: Number.parseFloat(
              getComputedStyle(details, "::details-content").blockSize,
            ),
            shown: details.lastElementChild?.checkVisibility() ?? false,
          };
        }, id);
      // No summary has the focus: a disclosure that a script opens, as the
      // restore of the choices of the tab does, has its height at once.
      expect(await transition(page, "#history", "::details-content")).toBe(0);
      await page.evaluate(() => {
        document.querySelector("#history")?.setAttribute("open", "");
      });
      const whole = (await content("history")).height;
      expect(whole).toBeGreaterThan(0);
      await page.evaluate(() => {
        document.querySelector("#history")?.removeAttribute("open");
      });

      // The reader opens it: the content is there and starts with no height.
      await page.locator("#history > summary").click();
      const first = await content("history");
      expect(first.shown).toBe(true);
      expect(first.height).toBeLessThan(whole);
      expect(await transition(page, "#history", "::details-content")).toBe(
        0.15,
      );
      await expect
        .poll(async () => (await content("history")).height)
        .toBe(whole);

      // The reader closes it: the content is away at once, so the next
      // control takes the focus and nothing inside the disclosure does.
      await page.locator("#history > summary").click();
      expect(await content("history")).toEqual({height: 0, shown: false});
      await page.keyboard.press("Tab");
      expect(
        await page.evaluate(
          () => document.activeElement?.closest("details")?.id ?? "",
        ),
      ).not.toBe("history");
    });

    it("moves the popover of the navigation in", async () => {
      const {page, viewer} = moving;
      await page.setViewportSize({width: 800, height: 720});
      await page.emulateMedia({reducedMotion: "no-preference"});
      await visit(page, viewer.base + item, item);
      expect(await transition(page, "#site-nav")).toBe(0.15);
      await page.setViewportSize(wide);
      // The column of a wide window is no popover and does not move.
      expect(await transition(page, "#site-nav")).toBe(0);
    });
  });

  describe("for a reader who asked for less motion", () => {
    it("shows the next page, a disclosure and the popover at once", async () => {
      const {page, viewer} = moving;
      await page.setViewportSize({width: 800, height: 720});
      await page.emulateMedia({reducedMotion: "reduce"});
      await visit(page, viewer.base + "/work/", "work");
      await page.locator(`.work-list__title[href="${item}"]`).click();
      await page.waitForURL("**" + item);
      await page.locator("[data-live-pause]:not([hidden])").waitFor();
      expect((await reveal(page))?.transition).toBe(false);

      await page.locator("#history > summary").focus();
      expect(await transition(page, "#history", "::details-content")).toBe(0);
      await page.locator("#history > summary").click();
      expect(await page.evaluate(() => document.getAnimations().length)).toBe(
        0,
      );

      expect(await transition(page, "#site-nav")).toBe(0);
      await page.getByRole("button", {name: "Navigation"}).click();
      await page.locator("#site-nav").waitFor({state: "visible"});
      expect(await page.evaluate(() => document.getAnimations().length)).toBe(
        0,
      );
    });
  });

  describe.each<Scheme>(["light", "dark"])(
    "in a forced palette on a %s system",
    (scheme) => {
      const forced = async (page: Page): Promise<void> => {
        await page.emulateMedia({forcedColors: "active", colorScheme: scheme});
      };

      it(
        "gives every mark, bar, line and box a boundary in a system color",
        crawl,
        async () => {
          const {page, viewer} = session;
          await forced(page);
          for (const path of graphic) {
            await visit(page, viewer.base + path, path);
            expect(await unbounded(page), path).toEqual([]);
            await audit(page, `${path} in a forced palette, ${scheme}`);
          }
        },
      );

      it("shows the page shown, a pressed value and the option in force as an inverse fill", async () => {
        const {page, viewer} = session;
        await forced(page);
        await visit(page, viewer.base + "/decisions/", "decisions");
        const colors = await palette(page);
        const inverse = [colors.CanvasText, colors.Canvas];
        const fill = (selector: string): Promise<string[]> =>
          page
            .locator(selector)
            .first()
            .evaluate((element) => {
              const style = getComputedStyle(element);
              return [style.backgroundColor, style.color];
            });
        expect(await fill('.sidebar-nav__link[aria-current="page"]')).toEqual(
          inverse,
        );
        await page.locator("[data-filter-value]").first().click();
        expect(await fill('[data-filter-value][aria-pressed="true"]')).toEqual(
          inverse,
        );
        await audit(page, `a pressed value in a forced palette, ${scheme}`);

        await visit(page, viewer.base + "/flow/", "flow");
        await page.locator("#flow-view > summary").click();
        expect(
          await fill('[data-choice="true"] [aria-current="true"]'),
        ).toEqual(inverse);
        await audit(page, `the controls in a forced palette, ${scheme}`);
      });

      it(
        "draws a line around the cell of a step that is due and a dashed line around that of a failing step",
        crawl,
        async () => {
          const {page, viewer} = session;
          await forced(page);
          const line = (mark: string): Promise<string[]> =>
            page
              .locator(`.step-track__step[data-mark="${mark}"]`)
              .first()
              .evaluate((cell) => {
                const style = getComputedStyle(cell);
                return [
                  style.outlineStyle,
                  style.outlineWidth,
                  style.outlineColor,
                ];
              });
          for (const [path, marks] of [
            [item, ["due"]],
            ["/work/refund-ledger-q7wd", ["failing"]],
            ["/work/", ["due", "failing"]],
          ] as const) {
            await visit(page, viewer.base + path, path);
            const colors = await palette(page);
            for (const mark of marks) {
              expect(await line(mark), `${path} ${mark}`).toEqual([
                mark === "due" ? "solid" : "dashed",
                "1px",
                colors.CanvasText,
              ]);
            }
            expect((await line("done"))[0], path).toBe("none");
            await audit(page, `${path} in a forced palette, ${scheme}`);
          }
        },
      );

      it("draws the focus, the neighbors of a box, the row of a link and a change in the highlight color", async () => {
        const {page, viewer} = session;
        await forced(page);
        await visit(page, viewer.base + "/flow/", "flow");
        const colors = await palette(page);
        await page.keyboard.press("Tab");
        expect(
          await page.evaluate(() => {
            const style = getComputedStyle(
              document.activeElement ?? document.body,
            );
            return [style.outlineStyle, style.outlineWidth];
          }),
        ).toEqual(["solid", "2px"]);
        const from = await page
          .locator("[data-from]")
          .first()
          .getAttribute("data-from");
        const node = page.locator(`[id="${from ?? ""}"]`);
        await node.focus();
        expect(
          await node
            .locator(".flow-graph__box")
            .first()
            .evaluate((box) => {
              const style = getComputedStyle(box);
              return [style.stroke, style.strokeWidth];
            }),
        ).toEqual([colors.Highlight, "3px"]);
        await expect
          .poll(() =>
            page
              .locator(".flow-graph__line[data-near] .flow-graph__edge")
              .first()
              .evaluate((edge) => getComputedStyle(edge).stroke),
          )
          .toBe(colors.Highlight);

        await visit(page, viewer.base + "/work/", "work");
        const id = await page
          .locator(".work-list__row")
          .first()
          .getAttribute("id");
        // The reader comes to the row from another page.
        await visit(page, viewer.base + "/", "overview");
        await visit(page, `${viewer.base}/work/#${id ?? ""}`, "a row");
        const row = page.locator(".work-list__row:target");
        const outline = (): Promise<string[]> =>
          row.evaluate((element) => {
            const style = getComputedStyle(element);
            return [style.outlineStyle, style.outlineWidth, style.outlineColor];
          });
        expect(await outline()).toEqual(["solid", "2px", colors.Highlight]);
        // The mark of a change is thinner, and a mark that was seen is away.
        const other = page.locator(".work-list__row").nth(1);
        const marked = (state: string): Promise<string[]> =>
          other.evaluate((element, state) => {
            element.setAttribute("data-changed", state);
            const style = getComputedStyle(element);
            return [style.outlineStyle, style.outlineWidth, style.outlineColor];
          }, state);
        expect(await marked("new")).toEqual(["solid", "1px", colors.Highlight]);
        expect((await marked("seen"))[0]).toBe("none");
      });
    },
  );

  describe("for a reader who asked for more contrast", () => {
    it("sets the metadata in the color of the supporting text", async () => {
      const {page, viewer} = session;
      await page.emulateMedia({contrast: "more"});
      await visit(page, viewer.base + "/", "overview");
      const colors = (): Promise<string[]> =>
        page.evaluate(() => {
          const style = getComputedStyle(document.body);
          return [
            style.getPropertyValue("--muted"),
            style.getPropertyValue("--secondary"),
          ];
        });
      const [muted, secondary] = await colors();
      expect(muted).toBe(secondary);
      await audit(page, "the overview with more contrast");
      await page.emulateMedia({contrast: null});
      const [plain] = await colors();
      expect(plain).not.toBe(secondary);
    });
  });

  describe("the text", () => {
    it("balances a heading and a lead, and leaves no single word at the end of a paragraph", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + item, item);
      const wrap = (selector: string): Promise<string[]> =>
        page
          .locator(selector)
          .first()
          .evaluate((element) => {
            const style = getComputedStyle(element);
            return [style.textWrapStyle, style.whiteSpace];
          });
      expect((await wrap("h1"))[0]).toBe("balance");
      expect((await wrap("h2"))[0]).toBe("balance");
      expect((await wrap(".page-head__lead"))[0]).toBe("balance");
      expect((await wrap(".prose p"))[0]).toBe("pretty");
      // Text that stays on one line keeps doing so.
      expect(await wrap("p.result-pips")).toEqual(["pretty", "nowrap"]);
    });
  });

  describe("the width of the page", () => {
    it("is the same for a page that scrolls and a page that does not", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + "/diagrams/", "diagrams");
      const scrolls = (): Promise<boolean> =>
        page.evaluate(
          () => document.documentElement.scrollHeight > innerHeight,
        );
      expect(await scrolls()).toBe(false);
      const short = await frame(page);
      await visit(page, viewer.base + item, item);
      expect(await scrolls()).toBe(true);
      const long = await frame(page);
      // The scrollbar of a desktop takes room, and both pages keep it free.
      expect(long.width).toBeLessThan(wide.width);
      expect(short).toEqual(long);
      expect(long.end).toBeGreaterThan(0);
    });
  });

  describe("on paper", () => {
    const controls = [
      ".skip-link",
      ".nav-toggle",
      ".header-tools",
      ".live",
      ".sidebar-nav",
      ".breadcrumb",
      ".sequence",
      ".list-filter",
      ".button",
      ".flow-graph__head",
      ".flow-phases",
      ".flow-list__action",
    ];
    const printed = async (page: Page, url: string): Promise<void> => {
      await page.emulateMedia({media: null});
      await page.setViewportSize(paper);
      await visit(page, url, url);
      await page.emulateMedia({media: "print"});
    };
    /** The closed disclosures whose content the page does not show. */
    const folded = (page: Page): Promise<string[]> =>
      page.evaluate(() =>
        [...document.querySelectorAll("details:not([open])")]
          .filter(
            (details) =>
              details.checkVisibility() &&
              ![...details.children].some(
                (child) =>
                  child.tagName !== "SUMMARY" &&
                  child.checkVisibility({contentVisibilityAuto: true}),
              ),
          )
          .map((details) => details.id),
      );
    it(
      "shows the document without the controls, with every disclosure open and no wider than the page",
      crawl,
      async () => {
        const {page, viewer} = session;
        for (const path of [
          "/",
          "/work/",
          item,
          "/decisions/",
          "/decisions/refund-window-7k2f",
          "/critiques/refund-plan-phue",
          "/plan",
          "/log/",
        ]) {
          await printed(page, viewer.base + path);
          expect(await shown(page, controls), path).toEqual([]);
          expect(await folded(page), path).toEqual([]);
          expect(await sideways(page), path).toBeLessThanOrEqual(0);
          expect(
            await shown(page, [".site-header__brand", "h1", ".page-footer"]),
            path,
          ).toHaveLength(3);
        }
        await page.emulateMedia({media: null});
        // On the screen the disclosures of the page are closed again.
        expect((await folded(page)).length).toBeGreaterThan(0);
      },
    );

    it("keeps a phase of the map, a row of a list and the cells of the steps whole on a page, and the fill of a cell", async () => {
      const {page, viewer} = session;
      for (const [path, parts] of [
        [
          "/",
          [
            ".phase-map__phase",
            ".stat-group",
            ".needs-list__item",
            ".activity-list__item",
          ],
        ],
        [item, [".step-track", ".criteria__item"]],
        ["/decisions/", [".open-decision__item"]],
        ["/work/", [".dependency-graph__drawing", ".work-list__row"]],
      ] as const) {
        await printed(page, viewer.base + path);
        for (const part of parts) {
          const breaks = await page
            .locator(part)
            .evaluateAll((all) => [
              ...new Set(all.map((one) => getComputedStyle(one).breakInside)),
            ]);
          expect(breaks, `${path} ${part}`).toEqual(["avoid"]);
        }
      }
      await printed(page, viewer.base + item);
      expect(
        await page
          .locator('.step-track__step[data-mark="due"]')
          .first()
          .evaluate((cell) => getComputedStyle(cell).printColorAdjust),
      ).toBe("exact");
    });

    it("writes the address of a link to another site after its text, and none for a link of the viewer", async () => {
      const {page, viewer} = session;
      await printed(page, viewer.base + "/plan");
      const after = (selector: string): Promise<string> =>
        page
          .locator(selector)
          .first()
          .evaluate((link) => getComputedStyle(link, "::after").content);
      expect(await after('.layout__main a[href^="https://example.com"]')).toBe(
        '" (https://example.com/shop-app)"',
      );
      expect(await after('.layout__main a[href^="/"]')).toBe("none");
      expect(await sideways(page)).toBeLessThanOrEqual(0);
    });

    it(
      "fits the drawing of the flow and the graph of the work to the width of the page",
      crawl,
      async () => {
        const {page, viewer} = session;
        for (const [path, drawing] of [
          ["/flow/", ".flow-graph__drawing"],
          ["/flow/?fold=none", ".flow-graph__drawing"],
          ["/work/", ".dependency-graph__drawing"],
        ] as const) {
          await printed(page, viewer.base + path);
          expect(await shown(page, controls), path).toEqual([]);
          expect(await sideways(page), path).toBeLessThanOrEqual(0);
          const box = await page
            .locator(`${drawing}:visible`)
            .first()
            .boundingBox();
          expect(box?.x, path).toBeGreaterThanOrEqual(0);
          expect(
            (box?.x ?? 0) + (box?.width ?? paper.width),
            path,
          ).toBeLessThanOrEqual(paper.width);
          // The whole drawing is on the page: its box scrolls nothing.
          expect(
            await page.evaluate(
              () =>
                [
                  ...document.querySelectorAll(
                    ".flow-graph__canvas, .dependency-graph__canvas",
                  ),
                ].filter(
                  (canvas) =>
                    canvas.checkVisibility() &&
                    (canvas.scrollWidth > canvas.clientWidth ||
                      canvas.scrollHeight > canvas.clientHeight),
                ).length,
            ),
            path,
          ).toBe(0);
        }
      },
    );

    it("prints a work item upright and the flow on its side, in the light mode whatever the choice", async () => {
      const {page, viewer} = session;
      await visit(page, viewer.base + item, item);
      await page.getByRole("button", {name: "Dark mode"}).click();
      const ground = (): Promise<string> =>
        page.evaluate(() => getComputedStyle(document.body).backgroundColor);
      const dark = await ground();
      await page.evaluate(() => {
        const seen: string[] = [];
        (globalThis as {printed?: string[]}).printed = seen;
        addEventListener("beforeprint", () => {
          seen.push(getComputedStyle(document.body).backgroundColor);
        });
      });
      const size = (pdf: Buffer): number[] =>
        /\/MediaBox ?\[0 0 ([\d.]+) ([\d.]+)\]/
          .exec(pdf.toString("latin1"))
          ?.slice(1)
          .map((side) => Math.round(Number(side))) ?? [];
      const upright = size(await page.pdf({preferCSSPageSize: true}));
      expect(upright[0]).toBeLessThan(upright[1] ?? 0);
      // The page was light while the browser printed it, with the surface
      // of the light mode as its ground, and is dark again.
      expect(
        await page.evaluate(() => (globalThis as {printed?: string[]}).printed),
      ).toEqual(["rgb(249, 250, 251)"]);
      expect(await ground()).toBe(dark);

      await visit(page, viewer.base + "/flow/", "flow");
      const lying = size(await page.pdf({preferCSSPageSize: true}));
      expect(lying[0]).toBeGreaterThan(lying[1] ?? 0);
      await page.getByRole("button", {name: "Dark mode"}).click();
    });

    it("opens the disclosures for the print in a browser whose styles cannot", async () => {
      const old = await viewers.open(join(fixtures, "order-refunds"), "light");
      try {
        const {page, viewer} = old;
        await page.addInitScript(() => {
          const supports = CSS.supports.bind(CSS);
          CSS.supports = (...query: [string, string?]) =>
            !query[0].includes("::details-content") &&
            (query[1] === undefined
              ? supports(query[0])
              : supports(query[0], query[1]));
          const states: number[] = [];
          (globalThis as {folds?: number[]}).folds = states;
          // This listener runs before the one of the page, so at the end of
          // the print it still sees what the page opened for it.
          addEventListener("afterprint", () => {
            states.push(
              document.querySelectorAll("details:not([open])").length,
            );
          });
        });
        await visit(page, viewer.base + item, item);
        const closed = (): Promise<number> =>
          page.evaluate(
            () => document.querySelectorAll("details:not([open])").length,
          );
        const before = await closed();
        expect(before).toBeGreaterThan(0);
        await page.pdf();
        expect(
          await page.evaluate(() => (globalThis as {folds?: number[]}).folds),
        ).toEqual([0]);
        expect(await closed()).toBe(before);
        // The print is no choice of the reader: the tab keeps none.
        expect(
          await page.evaluate(() =>
            Object.keys(sessionStorage).filter((key) =>
              key.startsWith("agent-cli-workflow-disclosures:"),
            ),
          ),
        ).toEqual([]);
      } finally {
        await old.close();
      }
    });
  });
});
