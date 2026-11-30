import {join} from "node:path";
import type {Locator, Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {
  atRest,
  audit,
  fixtures,
  harness,
  sideways,
  visit,
  type Session,
} from "./support/viewer.js";

// order-refunds has a failing work item, an open decision and verdicts, so
// its lists have rows of every tone. store-credit has a deprecated decision,
// which the decision list keeps in a closed disclosure.
const bundle = join(fixtures, "order-refunds");
const folding = join(fixtures, "store-credit");
const phone = {width: 390, height: 844};
const wide = {width: 1280, height: 800};

// The work items in the order of the work page.
const work = [
  "Refund API",
  "Refund email",
  "Refund ledger entry",
  "Refund report",
];

const top = async (place: Locator): Promise<number> =>
  (await place.boundingBox())?.y ?? Number.NaN;

/** Where the sticky header ends in the window. */
const headerEnd = async (page: Page): Promise<number> => {
  const box = await page.getByRole("banner").boundingBox();
  return (box?.y ?? 0) + (box?.height ?? 0);
};

const fill = (place: Locator): Promise<string> =>
  place.evaluate((node) => getComputedStyle(node).backgroundColor);

const focusedText = (page: Page): Promise<string> =>
  page.evaluate(() => document.activeElement?.textContent.trim() ?? "");

/** The room that the place keeps free above it when a link brings it into view. */
const room = (place: Locator): Promise<number> =>
  place.evaluate((node) =>
    Number.parseFloat(getComputedStyle(node).scrollMarginTop),
  );

/**
 * For each link of the outline, whether its part is in the page and the part
 * of the next link follows it there: the order of the keyboard and of a
 * screen reader.
 */
const inOrder = (page: Page): Promise<boolean[]> =>
  page.locator("[data-outline] a").evaluateAll((all) => {
    const parts = all.map((link) =>
      document.querySelector(
        `[id="${link.getAttribute("href")?.slice(1) ?? ""}"]`,
      ),
    );
    return parts.map((part, i) => {
      const next = parts[i + 1];
      return (
        part !== null &&
        (next === undefined ||
          (next !== null &&
            (part.compareDocumentPosition(next) &
              Node.DOCUMENT_POSITION_FOLLOWING) !==
              0))
      );
    });
  });

/** How far down the window the part of each link of the outline starts. */
const partTops = (page: Page): Promise<number[]> =>
  page
    .locator("[data-outline] a")
    .evaluateAll((all) =>
      all.map(
        (link) =>
          document
            .querySelector(
              `[id="${link.getAttribute("href")?.slice(1) ?? ""}"]`,
            )
            ?.getBoundingClientRect().top ?? Number.NaN,
      ),
    );

/**
 * Whether the browser tells assistive technology that the button of the
 * navigation is expanded. The popover gives the button this state, with no
 * attribute in the page.
 */
const expanded = async (page: Page): Promise<unknown> => {
  const client = await page.context().newCDPSession(page);
  const {nodes} = await client.send("Accessibility.getFullAXTree");
  await client.detach();
  return nodes
    .find(
      (node) =>
        node.role?.value === "button" && node.name?.value === "Navigation",
    )
    ?.properties?.find((property) => property.name === "expanded")?.value.value;
};

describe.each(["light", "dark"] as const)(
  "the place of the reader in the workflow viewer in %s mode",
  (scheme) => {
    const viewers = harness();
    let session: Session;
    let still: Session;

    beforeAll(async () => {
      await viewers.start("agent-track-place-");
      session = await viewers.open(bundle, scheme);
      still = await viewers.open(bundle, scheme, {javaScript: false});
    });
    afterAll(async () => {
      await session.close();
      await still.close();
      await viewers.stop();
    });

    describe("a link to a row", () => {
      // The windows are short, so each page can bring its row to the top.
      // The rows of a table are boxes of their own in the narrow window and
      // rows of the table in the wide one.
      const short = {width: 390, height: 420};
      const low = {width: 1280, height: 300};
      const rows = [
        ["/work/", "item-work-refund-ledger-q7wd"],
        ["/work/refund-api-k3ne", "criterion-c2"],
        ["/research/", "question-refund-window"],
        ["/plan", "criterion-s2"],
      ] as const;

      it(
        "brings the row into view below the sticky header and marks it",
        {timeout: 120_000},
        async () => {
          const {page, viewer} = session;
          for (const [view, [path, id]] of [short, low].flatMap((window) =>
            rows.map((row) => [window, row] as const),
          )) {
            await page.setViewportSize(view);
            const row = page.locator(`[id="${id}"]`);
            await visit(page, viewer.base + path, path);
            const plain = await fill(row);
            const size = await row.boundingBox();

            // The reader comes to the row from another page.
            await visit(page, viewer.base + "/", "overview");
            await visit(page, `${viewer.base}${path}#${id}`, path);
            await expect
              .poll(async () => (await top(row)) - (await headerEnd(page)), {
                message: `${path}#${id}`,
              })
              .toBeGreaterThanOrEqual(15);
            expect(await page.evaluate(() => scrollY), path).toBeGreaterThan(0);
            // The mark is a fill: the row keeps its size, so nothing moves.
            expect(await fill(row), path).not.toBe(plain);
            const marked = await row.boundingBox();
            expect(marked?.width, path).toBe(size?.width);
            expect(marked?.height, path).toBe(size?.height);
            expect(
              await row.evaluate((node) => {
                const style = getComputedStyle(node);
                return [style.outlineStyle, style.borderLeftWidth];
              }),
              path,
            ).toEqual(["none", "0px"]);
            await audit(
              page,
              `${path}#${id} at ${String(view.width)}px, ${scheme}`,
            );
          }
        },
      );

      it("stays clear of the header when the status row of the live updates shows", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(short);
        const [path, id] = rows[1];
        await visit(page, viewer.base + path, path);
        const before = await headerEnd(page);
        const pause = page.getByRole("button", {name: "Pause live updates"});
        const row = page.locator(`[id="${id}"]`);
        const quiet = await room(row);
        await pause.click();
        await expect.poll(() => headerEnd(page)).toBe(before + 41);
        await expect.poll(() => room(row)).toBe(quiet + 41);
        await page.evaluate((hash) => {
          location.hash = hash;
        }, id);
        await expect
          .poll(async () => (await top(row)) - (await headerEnd(page)))
          .toBeGreaterThanOrEqual(15);
        await page.getByRole("button", {name: "Resume live updates"}).click();
      });

      it(
        "stays clear of the header on a page without its scripts",
        {timeout: 60_000},
        async () => {
          const {page, viewer} = still;
          for (const [view, [path, id]] of [short, low].flatMap((window) =>
            rows.map((row) => [window, row] as const),
          )) {
            await page.setViewportSize(view);
            await page.goto(viewer.base + "/");
            await page.goto(`${viewer.base}${path}#${id}`);
            const row = page.locator(`[id="${id}"]`);
            expect(
              (await top(row)) - (await headerEnd(page)),
              path,
            ).toBeGreaterThanOrEqual(15);
          }
        },
      );
    });

    describe("the focus", () => {
      it("leaves the page where it is when it goes to a control of the header", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/plan", "plan");
        await page.evaluate(() => {
          scrollTo(0, 600);
        });
        await page.getByRole("banner").getByRole("link").focus();
        await page.keyboard.press("Tab");
        expect(
          await page.evaluate(() =>
            document.activeElement?.hasAttribute("data-live-pause"),
          ),
        ).toBe(true);
        expect(await page.evaluate(() => scrollY)).toBe(600);
      });

      it("comes into view below the header when it goes back up the page", async () => {
        const {page, viewer} = session;
        await page.setViewportSize({width: 1280, height: 300});
        await visit(page, viewer.base + "/work/", "work");
        const title = page.locator(".work-list__title").first();
        const last = page.locator("main a").last();
        await last.focus();
        expect(await top(title)).toBeLessThan(await headerEnd(page));
        await title.focus();
        expect(
          (await top(title)) - (await headerEnd(page)),
        ).toBeGreaterThanOrEqual(15);
      });
    });

    describe("previous and next", () => {
      const places = (page: Page, end: boolean): Locator =>
        page.getByRole("navigation", {
          name: `Work: previous and next${end ? ", at the end of the page" : ""}`,
          exact: true,
        });

      it(
        "lead through the records in the order of the list page, without a script",
        {timeout: 60_000},
        async () => {
          const {page, viewer} = still;
          await page.setViewportSize(wide);
          await page.goto(viewer.base + "/work/");
          expect(
            await page.locator(".work-list__title").allInnerTexts(),
          ).toEqual(work);

          await page.goto(viewer.base + "/work/refund-api-k3ne");
          for (const [i, title] of work.entries()) {
            expect(
              await page.getByRole("heading", {level: 1}).innerText(),
            ).toBe(title);
            const before = work[i - 1];
            const after = work[i + 1];
            for (const end of [false, true]) {
              const place = places(page, end);
              expect(await place.locator("p").innerText(), title).toBe(
                `${String(i + 1)} of ${String(work.length)}`,
              );
              expect(
                await place.getByRole("link").allTextContents(),
                title,
              ).toEqual([
                ...(before ? [`Previous: ${before}`] : []),
                ...(after ? [`Next: ${after}`] : []),
              ]);
              // Each word keeps its place at the ends of the list.
              expect(
                await place.locator(".sequence__link").allTextContents(),
                title,
              ).toEqual([
                before ? `Previous: ${before}` : "Previous",
                after ? `Next: ${after}` : "Next",
              ]);
            }
            // The second one is the last part of the content of the page.
            const last = page.locator("main > :last-child > :last-child");
            expect(await top(places(page, false))).toBeLessThan(
              await top(last),
            );
            expect(await last.getAttribute("aria-label")).toBe(
              "Work: previous and next, at the end of the page",
            );
            if (after) {
              await places(page, true).locator("a[rel='next']").click();
            }
          }
          await places(page, false).locator("a[rel='prev']").click();
          expect(await page.getByRole("heading", {level: 1}).innerText()).toBe(
            "Refund ledger entry",
          );
        },
      );

      it("keep the position of a record that the list page folds", async () => {
        const {page, viewer, close} = await viewers.open(folding, scheme, {
          javaScript: false,
        });
        await page.goto(viewer.base + "/decisions/");
        const folded = page.locator("details#deprecated");
        expect(await folded.getAttribute("open")).toBeNull();
        expect(
          await page
            .locator(".record-list__table a[href^='/decisions/']")
            .evaluateAll((links) => [
              ...new Set(links.map((a) => a.getAttribute("href"))),
            ]),
        ).toEqual([
          "/decisions/credit-latency-kept-k4wd",
          "/decisions/credit-latency-first-m2qd",
        ]);
        expect(
          await folded
            .locator("a[href='/decisions/credit-latency-first-m2qd']")
            .count(),
        ).toBe(1);

        await page.goto(viewer.base + "/decisions/credit-latency-first-m2qd");
        const place = page.getByRole("navigation", {
          name: "Decisions: previous and next",
          exact: true,
        });
        expect(await place.locator("p").innerText()).toBe("2 of 2");
        expect(await place.getByRole("link").allTextContents()).toEqual([
          "Previous: The slow credit API ships as it is",
        ]);
        await close();
      });

      it("stand on no page that a list does not show as a record", async () => {
        const {page, viewer} = still;
        for (const path of ["/", "/work/", "/plan", "/close-out"]) {
          await page.goto(viewer.base + path);
          expect(await page.locator(".sequence").count(), path).toBe(0);
        }
      });
    });

    describe("the navigation", () => {
      const toggle = (page: Page): Locator =>
        page.getByRole("button", {name: "Navigation"});
      const navigation = (page: Page): Locator => page.locator("[data-nav]");
      /** Waits for the popover to leave, which takes a short transition. */
      const gone = (page: Page): Promise<void> =>
        navigation(page).waitFor({state: "hidden"});

      it("is one list behind one button of the header on a narrow screen", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/", "overview");
        expect(await page.locator("nav[aria-label]").count()).toBe(1);
        await gone(page);
        const button = await toggle(page).boundingBox();
        expect(button?.width).toBeGreaterThanOrEqual(24);
        expect(button?.height).toBeGreaterThanOrEqual(24);
        expect(await headerEnd(page)).toBeGreaterThan(
          (button?.y ?? 0) + (button?.height ?? 0),
        );

        await toggle(page).click();
        const open = await navigation(page).boundingBox();
        expect(open?.y).toBeGreaterThanOrEqual(await headerEnd(page));
        expect((open?.x ?? 0) + (open?.width ?? 0)).toBeLessThanOrEqual(
          phone.width,
        );
        expect((open?.y ?? 0) + (open?.height ?? 0)).toBeLessThanOrEqual(
          phone.height,
        );
        expect(
          await page
            .getByRole("navigation", {name: "Pages of this change"})
            .getByRole("link")
            .allInnerTexts(),
        ).toEqual(
          expect.arrayContaining(["Overview", "Latest activity"]) as string[],
        );
        expect(await sideways(page)).toBe(0);
        // The popover comes in a short transition and has its colors after.
        await atRest(page);
        await audit(page, `the open navigation at 390px, ${scheme}`);
        // The button stays in reach above the navigation and closes it.
        await toggle(page).click();
        await gone(page);
      });

      it("opens and closes with the keyboard and keeps the order of the focus", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/", "overview");
        // The button is the first stop of the page after the skip link.
        await page.keyboard.press("Tab");
        expect(await focusedText(page)).toBe("Skip to the content");
        await page.keyboard.press("Tab");
        expect(
          await page.evaluate(() =>
            document.activeElement?.getAttribute("aria-label"),
          ),
        ).toBe("Navigation");
        expect(await expanded(page)).toBe(false);

        await page.keyboard.press("Enter");
        expect(await navigation(page).isVisible()).toBe(true);
        expect(await expanded(page)).toBe(true);
        // The links of the navigation follow the button in the focus order.
        await page.keyboard.press("Tab");
        expect(await focusedText(page)).toBe("Overview");
        await page.keyboard.press("Tab");
        expect(await focusedText(page)).toMatch(/^Flow/);

        await page.keyboard.press("Escape");
        await gone(page);
        expect(
          await page.evaluate(() =>
            document.activeElement?.getAttribute("aria-label"),
          ),
        ).toBe("Navigation");
      });

      it("closes when the reader presses outside it", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/", "overview");
        await toggle(page).click();
        expect(await navigation(page).isVisible()).toBe(true);
        await page.mouse.click(phone.width - 4, phone.height - 4);
        await gone(page);
      });

      it("closes when the reader follows a link to a part of the same page", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/", "overview");
        await toggle(page).click();
        await navigation(page)
          .getByRole("link", {name: "Latest activity"})
          .click();
        await gone(page);
        expect(new URL(page.url()).hash).toBe("#activity");
        const part = page.getByRole("heading", {name: "Latest activity"});
        await expect
          .poll(async () => (await top(part)) - (await headerEnd(page)))
          .toBeGreaterThanOrEqual(0);
        expect(await top(part)).toBeLessThan(phone.height);
      });

      it("leads to another page, which starts with the navigation closed", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/", "overview");
        await toggle(page).click();
        await navigation(page).getByRole("link", {name: /^Log/}).click();
        await page.waitForURL(viewer.base + "/log/");
        await gone(page);
      });

      it("works without a script", async () => {
        const {page, viewer} = still;
        await page.setViewportSize(phone);
        await page.goto(viewer.base + "/");
        await gone(page);
        await toggle(page).click();
        expect(await navigation(page).isVisible()).toBe(true);
        await page.keyboard.press("Escape");
        await gone(page);
        await toggle(page).click();
        await navigation(page).getByRole("link", {name: /^Log/}).click();
        await page.waitForURL(viewer.base + "/log/");
        expect(await page.getByRole("heading", {level: 1}).innerText()).toBe(
          "Log",
        );
      });

      it("is the column of a wide screen, in view with no button", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/work/", "work");
        expect(await page.locator("[data-nav], .sidebar-nav").count()).toBe(1);
        expect(
          await page
            .getByRole("navigation", {name: "Pages of this change"})
            .count(),
        ).toBe(1);
        expect(await toggle(page).count()).toBe(0);
        expect(await navigation(page).isVisible()).toBe(true);
        const column = await navigation(page).boundingBox();
        const main = await page.getByRole("main").boundingBox();
        expect((column?.x ?? 0) + (column?.width ?? 0)).toBeLessThanOrEqual(
          main?.x ?? 0,
        );
        await audit(page, `the navigation at 1280px, ${scheme}`);
      });

      it("stays behind its button on the page of the flow, which takes the whole width", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/flow/", "flow");
        await gone(page);
        await toggle(page).click();
        expect(await navigation(page).isVisible()).toBe(true);
        expect(await top(navigation(page))).toBeGreaterThanOrEqual(
          await headerEnd(page),
        );
        await page.keyboard.press("Escape");
        await gone(page);
      });
    });

    describe("the navigation of a window that widens", () => {
      const toggle = (page: Page): Locator =>
        page.getByRole("button", {name: "Navigation"});
      const navigation = (page: Page): Locator => page.locator("[data-nav]");
      /** Waits for the popover to leave, which takes a short transition. */
      const gone = (page: Page): Promise<void> =>
        navigation(page).waitFor({state: "hidden"});
      const open = (page: Page): Promise<boolean> =>
        navigation(page).evaluate((node) => node.matches(":popover-open"));

      it("closes the open popover when the navigation becomes the column", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/work/", "work");
        await toggle(page).click();
        expect(await open(page)).toBe(true);
        await page.setViewportSize(wide);
        await expect.poll(() => open(page)).toBe(false);
        // The navigation is the column again, beside the page and in view.
        expect(await navigation(page).isVisible()).toBe(true);
        const column = await navigation(page).boundingBox();
        const main = await page.getByRole("main").boundingBox();
        expect((column?.x ?? 0) + (column?.width ?? 0)).toBeLessThanOrEqual(
          main?.x ?? 0,
        );
        // A window that narrows again starts with the navigation closed.
        await page.setViewportSize(phone);
        await gone(page);
      });

      it("keeps the open popover on the page of the flow, which has no column", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/flow/", "flow");
        await toggle(page).click();
        expect(await open(page)).toBe(true);
        await page.setViewportSize(wide);
        await page.evaluate(
          () =>
            new Promise((resolve) => {
              requestAnimationFrame(resolve);
            }),
        );
        expect(await open(page)).toBe(true);
        await page.keyboard.press("Escape");
        expect(await open(page)).toBe(false);
      });
    });

    describe("the outline of a page", () => {
      const item = "/work/refund-api-k3ne";
      const outline = (page: Page): Locator => page.locator("[data-outline]");
      /** The links of the outline that mark the part in view. */
      const located = (page: Page): Promise<string[]> =>
        outline(page)
          .locator('a[aria-current="location"]')
          .evaluateAll((links) => links.map((link) => link.textContent.trim()));

      it("marks the part that the reader has in view", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + item, "item");
        // Above the first part the outline marks none.
        expect(await located(page)).toEqual([]);
        const criteria = outline(page).getByRole("link", {
          name: "Acceptance criteria",
        });
        const look = (): Promise<string[]> =>
          criteria.evaluate((node) => {
            const style = getComputedStyle(node);
            return [style.backgroundColor, style.fontWeight];
          });
        const plain = await look();
        await criteria.click();
        await expect.poll(() => located(page)).toEqual(["Acceptance criteria"]);
        // The mark is a fill and a weight of its own, inside a line that is
        // the same on every side of the link: no border on one side.
        const marked = await look();
        expect(marked[0]).not.toBe(plain[0]);
        expect(marked[1]).not.toBe(plain[1]);
        expect(
          await criteria.evaluate((node) => {
            const style = getComputedStyle(node);
            return [style.borderLeftWidth, style.boxShadow];
          }),
        ).toEqual(["0px", expect.stringMatching(/ 0px 0px 0px 1px inset$/)]);
        await audit(page, `the outline with its mark, ${scheme}`);

        // At the end of the page the last part of the text is in view, and
        // a link to a part that the window shows there marks that part.
        // What stands beside the text is in view with it and has no mark.
        const end = (): Promise<void> =>
          page.evaluate(() => {
            scrollTo(0, document.documentElement.scrollHeight);
          });
        await outline(page).getByRole("link", {name: "Status"}).click();
        await expect.poll(() => located(page)).toEqual(["Status"]);
        await end();
        await expect.poll(() => located(page)).toEqual(["Objective"]);
        await outline(page).getByRole("link", {name: "Description"}).click();
        await expect.poll(() => located(page)).toEqual(["Description"]);
        await outline(page)
          .getByRole("link", {name: "About this document"})
          .click();
        await expect.poll(() => located(page)).toEqual(["Objective"]);
        // In one column the part about the document follows the text, and
        // it is the last part of the window at the end of the page.
        await page.setViewportSize({width: 1100, height: wide.height});
        await outline(page).getByRole("link", {name: "Status"}).click();
        await end();
        await expect.poll(() => located(page)).toEqual(["About this document"]);
        await page.setViewportSize(wide);
        await page.evaluate(() => {
          scrollTo(0, 0);
        });
        await expect.poll(() => located(page)).toEqual([]);
      });

      it("marks the part in the navigation behind the button of a narrow screen", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(phone);
        // The reader comes to the part from another page.
        await visit(page, viewer.base + "/", "overview");
        await visit(page, `${viewer.base}${item}#criteria`, "item");
        await expect.poll(() => located(page)).toEqual(["Acceptance criteria"]);
        await page.getByRole("button", {name: "Navigation"}).click();
        const link = outline(page).locator('a[aria-current="location"]');
        expect(await link.isVisible()).toBe(true);
        await page.keyboard.press("Escape");
      });

      it("is a list of links without a script", async () => {
        const {page, viewer} = still;
        await page.setViewportSize(wide);
        await page.goto(`${viewer.base}${item}#criteria`);
        expect(await located(page)).toEqual([]);
        await outline(page).getByRole("link", {name: "Description"}).click();
        expect(new URL(page.url()).hash).toBe("#description");
      });

      it("lists the findings of a critique by group, and each finding leads to its entry and back to its row", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(
          page,
          viewer.base + "/critiques/refund-plan-phue",
          "critique",
        );
        const groups = outline(page).locator("details");
        expect(
          await groups.evaluateAll((all) =>
            all.map((group) =>
              (group.querySelector("summary")?.textContent ?? "")
                .replaceAll(/\s+/g, " ")
                .trim(),
            ),
          ),
        ).toEqual(["high1", "medium1"]);
        const finding = outline(page).getByRole("link", {
          name: "f2 A double refund is possible",
        });
        expect(await finding.isVisible()).toBe(true);
        await finding.click();
        expect(new URL(page.url()).hash).toBe("#finding-text-f2");
        const entry = page.locator('[id="finding-text-f2"]');
        expect(await entry.innerText()).toMatch(
          /^A double refund is possible\.\s+f2 in the list of findings$/,
        );
        await expect
          .poll(() => located(page))
          .toEqual(["f2 A double refund is possible"]);

        // The entry leads back to the row of its finding, which leads to
        // the entry.
        await entry
          .getByRole("link", {name: "f2 in the list of findings"})
          .click();
        expect(new URL(page.url()).hash).toBe("#finding-f2");
        const row = page.locator('[id="finding-f2"]');
        await expect
          .poll(async () => (await top(row)) - (await headerEnd(page)))
          .toBeGreaterThanOrEqual(0);
        expect(await top(row)).toBeLessThan(wide.height);
        expect(
          await row
            .getByRole("link", {name: "A double refund is possible"})
            .getAttribute("href"),
        ).toBe("#finding-text-f2");
        const back = await entry.getByRole("link").boundingBox();
        expect(back?.height).toBeGreaterThanOrEqual(24);
      });
    });

    describe("the page of a decision", () => {
      it("gives the reason after the decision, before what the decision applies to and answers", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(
          page,
          viewer.base + "/decisions/refund-window-7k2f",
          "decision",
        );
        const links = page.locator("[data-outline] a");
        expect(
          await links.evaluateAll((all) =>
            all.map((link) => link.textContent.trim()),
          ),
        ).toEqual([
          "Decision",
          "Reason",
          "Applies to",
          "Answers",
          "About this document",
        ]);
        // The parts stand in the page in the order of the outline: a wide
        // window shows what the decision applies to and answers beside its
        // text, and they follow the text for the keyboard and a screen
        // reader.
        expect(await inOrder(page)).toEqual([true, true, true, true, true]);
        // In one column they stand below each other in that order.
        await page.setViewportSize({width: 1100, height: wide.height});
        const tops = await partTops(page);
        expect(tops).toEqual(tops.toSorted((a, b) => a - b));
        expect(tops).not.toContain(Number.NaN);
        await page.setViewportSize(wide);
        // The reader has the reason on the first screen.
        const reason = page.getByRole("heading", {name: "Reason"});
        expect(await top(reason)).toBeLessThan(wide.height);
        // The state of the document starts the line below the lead, where
        // the link to the flow stands.
        const meta = page.locator(".page-head__meta");
        expect(await meta.innerText()).toMatch(/^State:\s+settled/);
        expect(
          await meta.getByRole("link", {name: "Show in the flow"}).count(),
        ).toBe(1);
      });
    });

    describe("the layout of a document", () => {
      const item = "/work/refund-api-k3ne";
      const text = (page: Page): Locator =>
        page.locator(".record-layout__main");
      const side = (page: Page): Locator => page.locator("[data-side-column]");
      const fits = async (page: Page): Promise<boolean> => {
        const mark = await side(page).getAttribute("data-fits");
        return mark !== null;
      };
      const end = (page: Page): Promise<void> =>
        page.evaluate(() => {
          scrollTo(0, document.documentElement.scrollHeight);
        });
      /** Whether the element has a scroll of its own, down or sideways. */
      const scrolls = (place: Locator): Promise<boolean> =>
        place.evaluate((node) => {
          const style = getComputedStyle(node);
          return (
            style.overflowY !== "visible" ||
            style.overflowX !== "visible" ||
            node.scrollHeight > node.clientHeight
          );
        });

      it("shows what stands beside the text in a column at the side, which stays in view while it has room in the window", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + item, "item");
        const [main, column] = await Promise.all([
          text(page).boundingBox(),
          side(page).boundingBox(),
        ]);
        expect(column?.x).toBeGreaterThan((main?.x ?? 0) + (main?.width ?? 0));
        expect(column?.y).toBe(main?.y);
        expect(column?.height).toBeLessThan(wide.height);
        // The column has room, so it stays below the header at the end of
        // the page.
        await expect.poll(() => fits(page)).toBe(true);
        await end(page);
        expect(await page.evaluate(() => scrollY)).toBeGreaterThan(200);
        expect(await top(side(page))).toBe((await headerEnd(page)) + 16);
        expect(await scrolls(side(page))).toBe(false);

        // In a window that is lower than the column, the column scrolls
        // with the page: the reader reaches its end with the scroll of the
        // page, and the column has no scroll of its own.
        const low = {width: wide.width, height: 300};
        await page.setViewportSize(low);
        await expect.poll(() => fits(page)).toBe(false);
        await page.evaluate(() => {
          scrollTo(0, 0);
        });
        const start = await top(side(page));
        expect(start).toBe(await top(text(page)));
        await page.evaluate(() => {
          scrollBy(0, 150);
        });
        expect(await top(side(page))).toBe(start - 150);
        expect(await scrolls(side(page))).toBe(false);
        await page
          .getByRole("heading", {name: "About this document"})
          .scrollIntoViewIfNeeded();
        const last = await side(page).locator("> :last-child").boundingBox();
        expect((last?.y ?? 0) + (last?.height ?? 0)).toBeGreaterThan(0);
        await page.setViewportSize(wide);
        await expect.poll(() => fits(page)).toBe(true);
        await audit(page, `a document with its column, ${scheme}`);
      });

      it("keeps the order of the page for the keyboard: the state, the criteria and the text, then what stands beside them, then the facts about the document", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + item, "item");
        expect(
          await page
            .locator("[data-outline] a")
            .evaluateAll((all) => all.map((link) => link.textContent.trim())),
        ).toEqual([
          "Status",
          "Acceptance criteria",
          "Description",
          "Objective",
          "Decisions applied",
          "About this document",
        ]);
        expect(await inOrder(page)).toEqual([
          true,
          true,
          true,
          true,
          true,
          true,
        ]);
        // The Tab key reaches the criteria before the links at the side.
        const order = await page
          .locator(".layout__main")
          .locator("a[href], button, summary")
          .evaluateAll((all) => all.map((node) => node.textContent.trim()));
        expect(order.indexOf("Verdict, self check")).toBeGreaterThan(-1);
        expect(order.indexOf("Verdict, self check")).toBeLessThan(
          order.indexOf("Refund within one day"),
        );
        expect(order.indexOf("Refund within one day")).toBeLessThan(
          order.indexOf("Details"),
        );
        // Below 1200px the page is one column in that order.
        await page.setViewportSize({width: 1100, height: wide.height});
        const tops = await partTops(page);
        expect(tops).toEqual(tops.toSorted((a, b) => a - b));
        expect(tops).not.toContain(Number.NaN);
        const [main, column] = await Promise.all([
          text(page).boundingBox(),
          side(page).boundingBox(),
        ]);
        expect(column?.y).toBeGreaterThanOrEqual(
          (main?.y ?? 0) + (main?.height ?? 0),
        );
        expect(column?.x).toBe(main?.x);
        await page.setViewportSize(wide);
      });

      it("scrolls the column with the page without a script", async () => {
        const {page, viewer} = still;
        await page.setViewportSize(wide);
        await page.goto(viewer.base + item);
        const [main, column] = await Promise.all([
          text(page).boundingBox(),
          side(page).boundingBox(),
        ]);
        expect(column?.x).toBeGreaterThan((main?.x ?? 0) + (main?.width ?? 0));
        expect(await fits(page)).toBe(false);
        const start = await top(side(page));
        await page.evaluate(() => {
          scrollBy(0, 150);
        });
        expect(await top(side(page))).toBe(start - 150);
        expect(await scrolls(side(page))).toBe(false);
      });
    });

    describe("the first screen of a phone", () => {
      it(
        "starts the rows of each list page above the fold",
        {timeout: 60_000},
        async () => {
          const {page, viewer} = session;
          await page.setViewportSize(phone);
          for (const path of [
            "/work/",
            "/decisions/",
            "/research/",
            "/critiques/",
            "/verdicts/",
            "/log/",
          ]) {
            await visit(page, viewer.base + path, path);
            const row = page
              .locator(
                ".work-list__row, .record-list__row, .open-decision__item",
              )
              .filter({visible: true})
              .first();
            expect(await top(row), path).toBeLessThan(phone.height);
            // The header names the change, and the head of the page does not
            // name it again.
            expect(
              await page.locator(".page-head__eyebrow").count(),
              path,
            ).toBe(0);
            expect(
              await page.getByRole("banner").getByRole("link").innerText(),
              path,
            ).toBe("Order refunds");
          }
        },
      );

      it("puts the rows of the work items before the summary, and the summary first on a wide screen", async () => {
        const {page, viewer} = session;
        const row = page.locator(".work-list__row").first();
        const summary = page.getByRole("region", {name: "Summary"});
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/work/", "work");
        expect(await top(row)).toBeLessThan(await top(summary));
        // The summary holds no control, so the focus keeps the order of
        // the page.
        expect(await summary.locator("a, button, summary").count()).toBe(0);
        await page.setViewportSize(wide);
        expect(await top(summary)).toBeLessThan(await top(row));
      });

      it("puts the rows of the validation list before the summary, with the tree check above the rows", async () => {
        const {page, viewer} = session;
        const row = page.locator(".work-list__row").first();
        const summary = page.getByRole("region", {name: "Summary"});
        const check = page.getByRole("link", {
          name: "Check every work item now",
        });
        await page.setViewportSize(phone);
        await visit(page, viewer.base + "/verdicts/", "verdicts");
        expect(await top(row)).toBeLessThan(await top(summary));
        expect(await top(check)).toBeLessThan(await top(row));
        expect(await summary.locator("a, button, summary").count()).toBe(0);
        // No tree check ran: the page says so one time, offers the check
        // one time and shows no column of tree checks.
        expect(await page.getByRole("main").innerText()).toContain(
          "No tree check ran for any of the 4 work items.",
        );
        expect(await page.locator('a[href*="/_/check"]').count()).toBe(1);
        expect(
          await page.getByRole("columnheader", {name: "Tree check"}).count(),
        ).toBe(0);
        await page.setViewportSize(wide);
        expect(await top(summary)).toBeLessThan(await top(row));
      });
    });

    describe("the head of the overview", () => {
      it("names the next action in its headline, then its skill and its owner, as the panel of what needs the reader does", async () => {
        const {page, viewer} = session;
        await page.setViewportSize(wide);
        await visit(page, viewer.base + "/", "overview");
        expect(await page.locator(".page-head__headline").innerText()).toBe(
          "Next: settle 1 decision.",
        );
        expect(await page.locator(".page-head__lead").innerText()).toBe(
          "Skill: settling-questions. Owner: finance.",
        );
        const panel = page.getByRole("region", {name: /^Needs you/});
        expect(
          await panel.getByRole("heading", {level: 2}).innerText(),
        ).toMatch(/^Needs you\s+6$/);
        expect(await panel.locator(".needs-list__item").count()).toBe(6);
        expect(
          await panel.getByRole("heading", {level: 3}).first().innerText(),
        ).toBe("Settle 1 decision");
      });
    });
  },
);
