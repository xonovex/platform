import {cp, mkdir, mkdtemp, readFile, writeFile} from "node:fs/promises";
import {join} from "node:path";
import {afterAll, beforeAll, describe, expect, it} from "vitest";
import {audit, auditPage, fixtures, harness, plugin} from "./support/viewer.js";

const example = join(plugin, "examples", "saved-searches");

/** A bundle of order-refunds with a diagram, a Git LFS pointer and an extension document. */
async function richBundle(root: string): Promise<string> {
  const bundle = join(root, "order-refunds");
  await cp(join(fixtures, "order-refunds"), bundle, {recursive: true});
  await mkdir(join(bundle, "diagrams"));
  await writeFile(
    join(bundle, "diagrams", "flow.svg"),
    '<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20" fill="#2563eb"/></svg>',
  );
  await writeFile(
    join(bundle, "diagrams", "order.png"),
    "version https://git-lfs.github.com/spec/v1\noid sha256:0\nsize 1\n",
  );
  await mkdir(join(bundle, "notes"));
  await writeFile(
    join(bundle, "notes", "idea.md"),
    "---\ntype: Team Note\ntitle: An idea\n---\n# Idea\n\nThe [plan](../plan.md) and the flow:\n\n![The flow](../diagrams/flow.svg)\n\n![The order](../diagrams/order.png)\n",
  );
  return bundle;
}

/** A copy of order-refunds whose plan no longer parses. */
async function brokenBundle(root: string): Promise<string> {
  const bundle = join(root, "order-refunds");
  await cp(join(fixtures, "order-refunds"), bundle, {recursive: true});
  return bundle;
}

/** Makes the plan of the bundle fail to parse, as an edit in progress does. */
async function breakPlan(bundle: string): Promise<void> {
  const plan = join(bundle, "plan.md");
  const text = await readFile(plan, "utf8");
  await writeFile(plan, text.replace("title:", "title: [unclosed"));
}

// The overview, every page of a type and one page of each type of document.
const bundlePages = [
  "/",
  "/research/",
  "/decisions/",
  "/critiques/",
  "/work/",
  "/verdicts/",
  "/deliveries/",
  "/log/",
  "/diagrams/",
  "/findings/",
  "/plan",
  "/research/refund-sources-4hki",
  "/decisions/refund-window-7k2f",
  "/critiques/refund-plan-phue",
  "/work/refund-api-k3ne",
  "/implementation/refund-api-k3ne/notes",
  "/verdicts/refund-api-k3ne",
  "/log/2026-11-15-validating-work-item-66cz",
  "/notes/idea",
];
const familyPages = [
  "/",
  "/payments-api/",
  "/payments-api/work/",
  "/payments-api/work/charge-k3ne",
];
// The delivery of the example: its section, each delivery text and the
// close-out of the change.
const delivery =
  "/deliveries/store-saved-searches-on-the-customer-account-gc6s";
const examplePages = [
  "/deliveries/",
  `${delivery}/commit-messages/store-saved-searches-4s6b`,
  `${delivery}/pull-request`,
  `${delivery}/comments/laza`,
  "/close-out",
];
// The accepted work item of loyalty-points and the flow page in the views
// that change its drawing: the default, every group unfolded, and a focus.
const acceptedPages = [
  "/",
  "/work/",
  "/work/points-api-r2xk",
  "/verdicts/points-api-r2xk",
  "/flow/",
  "/flow/?fold=none",
  "/flow/?focus=work/points-api-r2xk",
];
// The pages of a bundle whose latest read fails: each shows the last valid
// read under the out-of-date banner, and the findings page lists the
// findings of the failing read.
const outOfDatePages = ["/", "/plan", "/findings/"];
// A bundle that no read found valid has only its findings page.
const neverValidPages = ["/", "/findings/"];

/** The bundle a named case serves: the fixtures and the example as they are, and order-refunds with the documents it lacks. */
async function bundleOf(
  name: "order-refunds" | "shop" | "saved-searches" | "loyalty-points",
  root: string,
): Promise<string> {
  if (name === "shop" || name === "loyalty-points") return join(fixtures, name);
  if (name === "saved-searches") return example;
  return richBundle(await mkdtemp(join(root, "bundle-")));
}

describe("the pages of the workflow viewer", () => {
  const viewers = harness();
  const open = viewers.open;

  beforeAll(() => viewers.start("agent-cli-accessibility-"));
  afterAll(() => viewers.stop());

  it(
    "keep the mode a person chose over the system appearance, across pages and servers",
    {timeout: 180_000},
    async () => {
      const {viewer, page, close} = await open(join(fixtures, "shop"), "light");
      await auditPage(page, viewer.base + "/", "light before the switch");
      const mode = page.locator("[data-mode-switch]");
      expect(await mode.getAttribute("aria-pressed")).toBe("false");
      await mode.click();
      expect(await page.locator("html").getAttribute("data-theme")).toBe(
        "dark",
      );
      expect(await mode.getAttribute("aria-pressed")).toBe("true");
      // The links change color with a transition; axe-core reads the color
      // that the page shows, so the audit waits for the transitions to end.
      await page.waitForFunction(() =>
        document.getAnimations().every((a) => a.playState === "finished"),
      );
      await audit(page, "dark after the switch");
      await auditPage(
        page,
        viewer.base + "/payments-api/",
        "dark on another page",
      );
      expect(await page.locator("html").getAttribute("data-theme")).toBe(
        "dark",
      );
      // A new server takes a new port; the choice is a cookie of the host.
      const next = await viewers.serve(join(fixtures, "shop"));
      await page.goto(next.token);
      expect(await page.locator("html").getAttribute("data-theme")).toBe(
        "dark",
      );
      await page.locator("[data-mode-switch]").click();
      expect(await page.locator("html").getAttribute("data-theme")).toBe(
        "light",
      );
      await close();
    },
  );

  for (const scheme of ["light", "dark"] as const) {
    for (const [name, pages] of [
      ["order-refunds", bundlePages],
      ["shop", familyPages],
      ["saved-searches", examplePages],
      ["loyalty-points", acceptedPages],
    ] as const) {
      it(
        `have no axe violation in ${name} in the ${scheme} color scheme`,
        {timeout: 180_000},
        async () => {
          const bundle = await bundleOf(name, viewers.root());
          const {viewer, page, close} = await open(bundle, scheme);
          for (const path of pages) {
            await auditPage(page, viewer.base + path, `${scheme} ${path}`);
          }
          await close();
        },
      );
    }

    it(
      `have no axe violation under the out-of-date banner in the ${scheme} color scheme`,
      {timeout: 180_000},
      async () => {
        const bundle = await brokenBundle(
          await mkdtemp(join(viewers.root(), "bundle-")),
        );
        const {viewer, page, close} = await open(bundle, scheme);
        await auditPage(page, viewer.base + "/", `${scheme} / before`);
        await breakPlan(bundle);
        await expect
          .poll(
            async () => {
              await page.goto(viewer.base + "/");
              return page.locator("[data-out-of-date]").count();
            },
            {timeout: 30_000, interval: 250},
          )
          .toBe(1);
        for (const path of outOfDatePages) {
          await auditPage(page, viewer.base + path, `${scheme} ${path}`);
          expect(await page.locator("[data-out-of-date]").count(), path).toBe(
            1,
          );
        }
        await close();
      },
    );

    it(
      `have no axe violation on the findings of a bundle that was never valid in the ${scheme} color scheme`,
      {timeout: 180_000},
      async () => {
        const bundle = await brokenBundle(
          await mkdtemp(join(viewers.root(), "bundle-")),
        );
        await breakPlan(bundle);
        const {viewer, page, close} = await open(bundle, scheme);
        for (const path of neverValidPages) {
          await auditPage(page, viewer.base + path, `${scheme} ${path}`);
          expect(await page.locator("h1").textContent(), path).toContain(
            "Findings of",
          );
        }
        await close();
      },
    );

    it(
      `have no axe violation on a refusal in the ${scheme} color scheme`,
      {timeout: 180_000},
      async () => {
        const {viewer, page, close} = await open(
          join(fixtures, "shop"),
          scheme,
        );
        const missing = await page.goto(viewer.base + "/no-such-page");
        expect(missing?.status()).toBe(404);
        await audit(page, `${scheme} not found`);
        const stranger = await viewers
          .browser()
          .newContext({colorScheme: scheme});
        const outside = await stranger.newPage();
        const refused = await outside.goto(viewer.base + "/");
        expect(refused?.status()).toBe(403);
        await audit(outside, `${scheme} forbidden`);
        await stranger.close();
        await close();
      },
    );
  }
});
