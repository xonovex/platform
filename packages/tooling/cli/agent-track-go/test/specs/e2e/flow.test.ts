import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {fixtures, harness, type Session} from "./support/viewer.js";

// loyalty-points shows all its 8 documents in the default view: a decision,
// the plan, the package Points rollout with Points API and Points email, the
// item Points help page without a package, and the notes and the verdict of
// Points API.
const bundle = join(fixtures, "loyalty-points");
const focus = "/flow/?focus=work/points-api-r2xk";

/** Opens the page and expects it to answer without a redirect. */
async function go(page: Page, url: string): Promise<void> {
  const response = await page.goto(url);
  expect(response?.status(), url).toBe(200);
  expect(response?.request().redirectedFrom(), url).toBeNull();
}

/** Follows the link and waits for the page it names. */
async function follow(page: Page, link: Locator): Promise<string> {
  const href = await link.getAttribute("href");
  if (href === null) throw new Error("the control is not a link");
  const target = new URL(href, page.url()).href;
  await link.click();
  await page.waitForURL(target);
  return href;
}

function drawing(page: Page): Locator {
  return page.getByRole("region", {name: /^Flow of the documents\./});
}

/** Opens the disclosure when it is closed. */
async function unfold(disclosure: Locator): Promise<void> {
  if ((await disclosure.getAttribute("open")) === null) {
    await disclosure.locator("> summary").click();
  }
}

/** Closes the disclosure when it is open. */
async function fold(disclosure: Locator): Promise<void> {
  if ((await disclosure.getAttribute("open")) !== null) {
    await disclosure.locator("> summary").click();
  }
}

/** The disclosure that holds the controls of the view. */
function view(page: Page): Locator {
  return page.getByRole("group").filter({hasText: "Change the view"});
}

/**
 * A row of the controls of the view, shown: the disclosure starts closed,
 * and with JavaScript on the browser tab keeps it as the reader left it.
 */
async function controls(page: Page, row: string): Promise<Locator> {
  await unfold(view(page));
  return page.getByRole("list", {name: row});
}

function list(page: Page): Locator {
  return page.getByRole("group", {name: "Documents and links in this view"});
}

/**
 * The list of the view, shown: with JavaScript on the disclosure starts
 * closed in a wide window, and the browser tab keeps it as the reader left
 * it.
 */
async function openList(page: Page): Promise<Locator> {
  await unfold(list(page));
  return list(page);
}

/** The names of the links of the region, in the order of the page. */
async function linkNames(region: Locator): Promise<string[]> {
  const snapshot = await region.ariaSnapshot();
  return [...snapshot.matchAll(/- '?link "((?:[^"\\]|\\.)*)"/g)].map((m) =>
    (m[1] ?? "").replaceAll('\\"', '"'),
  );
}

// A box of the drawing is a link named by its kind, its title, its words and
// its action; the fold links of a column and of a package name no kind.
const boxName = /^(?:Focus: )?[A-Z][^:.]*: (.+?)\. /;

/** The names of the boxes of the drawing. */
async function boxes(page: Page): Promise<string[]> {
  return (await linkNames(drawing(page))).filter((name) => boxName.test(name));
}

/** The title of each box of the drawing, sorted. */
async function drawnTitles(page: Page): Promise<string[]> {
  return (await boxes(page))
    .map((name) => boxName.exec(name)?.[1] ?? "")
    .sort();
}

/** The title of each entry of the list, from its one action link, sorted. */
async function listedTitles(page: Page): Promise<string[]> {
  return (await linkNames(await openList(page)))
    .map((name) => /^(?:Focus on|Unfold the group) (.+)$/.exec(name)?.[1])
    .filter((title): title is string => title !== undefined)
    .sort();
}

/** Whether the element has the keyboard focus. */
function focused(locator: Locator): Promise<boolean> {
  return locator.evaluate((element) => element === document.activeElement);
}

const everyTitle = [
  "Loyalty points",
  "Notes for points-api-r2xk",
  "Points API",
  "Points email",
  "Points help page",
  "Points rollout",
  "The slow points API ships as it is",
  "Verdict of points-api-r2xk",
];

for (const javaScript of [true, false]) {
  describe(`the flow page with JavaScript ${javaScript ? "on" : "off"}`, () => {
    const viewers = harness();
    let session: Session;

    beforeAll(async () => {
      await viewers.start("agent-track-flow-");
      session = await viewers.open(bundle, "light", {javaScript});
    });
    afterAll(async () => {
      await session.close();
      await viewers.stop();
    });

    it(
      "changes the view with each phase and link control, which is a link",
      {timeout: 60_000},
      async () => {
        const {page, viewer} = session;
        for (const row of ["Phases", "Links"]) {
          await go(page, viewer.base + "/flow/");
          const count = await (
            await controls(page, row)
          )
            .getByRole("link")
            .count();
          expect(count, row).toBeGreaterThan(1);
          for (let i = 0; i < count; i++) {
            await go(page, viewer.base + "/flow/");
            const control = (await controls(page, row))
              .getByRole("link")
              .nth(i);
            // The link shows the title; its name adds the state and the
            // action.
            const title = (await control.innerText()).trim();
            const name = (await control.getAttribute("aria-label")) ?? "";
            const shown = name.startsWith(`${title}: shown. Hide `);
            if (!shown) expect(name).toMatch(`${title}: hidden. Show `);
            expect(await control.getAttribute("aria-current"), title).toBe(
              shown ? "true" : null,
            );
            const href = await follow(page, control);
            expect(new URL(page.url()).search, title).not.toBe("");
            const changed = (await controls(page, row)).getByRole("link", {
              name: new RegExp(`^${title}: `),
            });
            expect(await changed.innerText(), href).toBe(title);
            expect(await changed.getAttribute("aria-label"), href).toMatch(
              `${title}: ${shown ? "hidden. Show" : "shown. Hide"} `,
            );
            expect(await changed.getAttribute("aria-current"), href).toBe(
              shown ? null : "true",
            );
            if (row === "Phases") {
              const column = (await openList(page)).getByRole("region", {
                name: title,
                exact: true,
              });
              expect(await column.count(), href).toBe(shown ? 0 : 1);
            }
          }
        }
      },
    );

    it("answers a query that is not canonical with a redirect to the canonical URL", async () => {
      const {page, viewer} = session;
      for (const [query, canonical] of [
        ["?fold=none&open=work:none", "?fold=none"],
        ["?links=applies&links=chain&links=feeds&links=order", ""],
        [
          "?links=order&links=feeds&links=chain&links=applies&links=revisions",
          "?links=applies&links=chain&links=feeds&links=order&links=revisions",
        ],
        ["?phases=work&phases=work", "?phases=work"],
        ["?steps=1&focus=work/points-api-r2xk", "?focus=work/points-api-r2xk"],
      ] as const) {
        const response = await page.request.get(
          viewer.base + "/flow/" + query,
          {maxRedirects: 0},
        );
        expect(response.status(), query).toBe(302);
        const location = new URL(
          response.headers().location ?? "",
          viewer.base,
        );
        expect(location.pathname + location.search, query).toBe(
          "/flow/" + canonical,
        );
        await page.goto(viewer.base + "/flow/" + query);
        expect(new URL(page.url()).search, query).toBe(canonical);
        await go(page, viewer.base + "/flow/" + canonical);
      }
    });

    it("changes the number of boxes as a group folds and unfolds", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/");
      expect(await drawnTitles(page)).toEqual(everyTitle);
      await follow(
        page,
        drawing(page).getByRole("link", {
          name: "Points rollout (package). Fold the package.",
        }),
      );
      expect(new URL(page.url()).search).toBe(
        "?closed=work:work/points-rollout-h4nb",
      );
      const folded = await boxes(page);
      expect(folded.length).toBeLessThan(everyTitle.length);
      const group = drawing(page).getByRole("link", {
        name: /^Work package: Points rollout\. .* Unfold the group\.$/,
      });
      expect(await group.count()).toBe(1);
      expect(await drawnTitles(page)).not.toContain("Points API");
      await follow(page, group);
      expect(await drawnTitles(page)).toEqual(everyTitle);
      await follow(
        page,
        drawing(page).getByRole("link", {name: "Fold Work", exact: true}),
      );
      expect((await boxes(page)).length).toBe(folded.length);
      await follow(
        page,
        drawing(page).getByRole("link", {name: "Unfold Work", exact: true}),
      );
      expect(await drawnTitles(page)).toEqual(everyTitle);
      // The control states the size of the unfolded view before a person
      // follows it.
      await follow(
        page,
        (await controls(page, "Folding")).getByRole("link", {
          name: "Fold all groups",
        }),
      );
      expect((await boxes(page)).length).toBe(folded.length);
      const all = (await controls(page, "Folding")).getByRole("link", {
        name: /^Unfold all: /,
      });
      const stated = /^Unfold all: (\d+) boxes/.exec(
        (await all.getAttribute("aria-label")) ?? "",
      )?.[1];
      await follow(page, all);
      expect(String((await boxes(page)).length)).toBe(stated);
    });

    it("shows the focused document and only its neighbourhood", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/");
      await follow(
        page,
        (await openList(page)).getByRole("link", {name: "Focus on Points API"}),
      );
      expect(new URL(page.url()).search).toBe("?focus=work/points-api-r2xk");
      const panel = page.getByRole("region", {name: "Points API", exact: true});
      expect(await panel.innerText()).toMatch(
        /^Focus: Work item\s+Points API\s+to deliver, accepted/i,
      );
      expect(await panel.innerText()).toContain(
        "1 upstream, 3 downstream, 3 hidden",
      );
      // The first action of the panel leads to the page of the document.
      expect(await panel.getByRole("link").first().getAttribute("href")).toBe(
        "/work/points-api-r2xk",
      );
      expect(await panel.getByRole("link").first().innerText()).toBe(
        "Open the document",
      );
      const names = await boxes(page);
      expect(names.filter((name) => name.startsWith("Focus: "))).toEqual([
        "Focus: Work item: Points API. to deliver, accepted. Open the document.",
      ]);
      expect(await drawnTitles(page)).toEqual([
        "Notes for points-api-r2xk",
        "Points API",
        "Points email",
        "The slow points API ships as it is",
        "Verdict of points-api-r2xk",
      ]);
      expect(
        await page.getByText("3 documents off the path are hidden.").count(),
      ).toBe(1);
      const options = panel.getByRole("list", {name: "Rest"});
      await follow(page, options.getByRole("link", {name: "Dimmed"}));
      expect(await drawnTitles(page)).toEqual(everyTitle);
      await follow(page, panel.getByRole("link", {name: "Clear the focus"}));
      expect(new URL(page.url()).search).toBe("");
      expect(
        await page
          .getByRole("region", {name: "Points API", exact: true})
          .count(),
      ).toBe(0);
    });

    it("returns to the default view with Reset the view", async () => {
      const {page, viewer} = session;
      await go(page, viewer.base + "/flow/");
      // Only a changed view has the link, and it says what changed.
      const reset = page.getByRole("link", {name: "Reset the view"});
      const changes = view(page).locator("> summary");
      expect(await reset.count()).toBe(0);
      expect(await changes.innerText()).toContain(
        "Phases, links, documents and folding",
      );
      await follow(
        page,
        (await controls(page, "Phases")).getByRole("link", {
          name: /^Decisions: /,
        }),
      );
      await follow(
        page,
        (await controls(page, "Folding")).getByRole("link", {
          name: "Fold all groups",
        }),
      );
      expect(new URL(page.url()).search).toBe(
        "?phases=implementation&phases=plan&phases=verdicts&phases=work&fold=all",
      );
      expect(await changes.innerText()).toContain(
        "1 phase hidden, every group folded",
      );
      await follow(page, reset);
      expect(new URL(page.url()).pathname + new URL(page.url()).search).toBe(
        "/flow/",
      );
      expect(await drawnTitles(page)).toEqual(everyTitle);
      const byRule = (await controls(page, "Folding")).getByRole("link", {
        name: "Fold by the default rule",
      });
      expect(await byRule.getAttribute("aria-current")).toBe("true");
    });

    it("lets a keyboard reach and scroll the drawing and skip it to the list", async () => {
      const {page, viewer} = session;
      await page.setViewportSize({width: 800, height: 720});
      await go(page, viewer.base + "/flow/");
      const skip = page.getByRole("link", {
        name: "Skip the drawing to the list of links",
      });
      // The controls are closed, so the skip link follows their summary.
      await fold(view(page));
      await view(page).locator("> summary").focus();
      await page.keyboard.press("Tab");
      expect(await focused(skip)).toBe(true);
      // A window that does not hold the drawing has the steps to its phases
      // before it.
      const steps = await page
        .getByRole("navigation", {name: "Phases of the drawing"})
        .getByRole("link")
        .count();
      expect(steps).toBeGreaterThan(1);
      for (let i = 0; i <= steps; i++) await page.keyboard.press("Tab");
      const region = drawing(page);
      expect(await focused(region)).toBe(true);
      const size = await region.evaluate((e) => ({
        scroll: e.scrollWidth,
        client: e.clientWidth,
      }));
      expect(size.scroll).toBeGreaterThan(size.client);
      for (let i = 0; i < 5; i++) await page.keyboard.press("ArrowRight");
      await expect
        .poll(() => region.evaluate((e) => e.scrollLeft))
        .toBeGreaterThan(0);
      for (let i = 0; i <= steps; i++) await page.keyboard.press("Shift+Tab");
      expect(await focused(skip)).toBe(true);
      await page.keyboard.press("Enter");
      await page.waitForURL(/#flow-list$/);
      expect(await focused(list(page).locator("> summary"))).toBe(true);
      await page.setViewportSize({width: 1280, height: 720});
    });

    it("names in the list the same documents as in the drawing", async () => {
      const {page, viewer} = session;
      for (const query of [
        "",
        "?fold=all",
        "?closed=work:work/points-rollout-h4nb",
        "?phases=verdicts&phases=work",
        "?links=chain",
      ]) {
        await go(page, viewer.base + "/flow/" + query);
        const drawn = await drawnTitles(page);
        expect(drawn.length, query).toBeGreaterThan(0);
        expect(await listedTitles(page), query).toEqual(drawn);
      }
      // The entry of the focused document has no Focus link of its own.
      await go(page, viewer.base + focus + "&rest=dim");
      expect([...(await listedTitles(page)), "Points API"].sort()).toEqual(
        await drawnTitles(page),
      );
    });
  });
}
