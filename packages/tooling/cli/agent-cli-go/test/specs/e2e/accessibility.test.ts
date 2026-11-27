import {spawn, type ChildProcess} from "node:child_process";
import {cp, mkdir, mkdtemp, readFile, rm, writeFile} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join, resolve} from "node:path";
import {createInterface} from "node:readline";
import {AxeBuilder} from "@axe-core/playwright";
import {chromium, type Browser, type Page} from "playwright-core";
import {afterAll, beforeAll, describe, expect, it} from "vitest";

// The success criterion of WCAG 2.2 AA that axe-core can check, and the
// earlier levels that it includes.
const tags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];
const project = resolve(import.meta.dirname, "..", "..", "..");
const fixtures = join(
  project,
  "internal",
  "workflow",
  "workflowtest",
  "testdata",
  "plans",
);
const plugin = resolve(
  project,
  "..",
  "..",
  "..",
  "runtime",
  "plugin",
  "plugin-workflow",
);
const skills = join(plugin, "skills");
const example = join(plugin, "examples", "saved-searches");

interface Viewer {
  process: ChildProcess;
  token: string;
  base: string;
}

/** Starts workflow serve on the bundle with a home of its own. */
async function serve(bundle: string, home: string): Promise<Viewer> {
  const binary = process.env.AGENT_CLI_BINARY;
  if (!binary) throw new Error("AGENT_CLI_BINARY is required");
  const env = {
    ...process.env,
    HOME: home,
    XDG_CONFIG_HOME: join(home, "config"),
    XDG_STATE_HOME: join(home, "state"),
    XDG_CACHE_HOME: join(home, "cache"),
    XDG_DATA_HOME: join(home, "data"),
  };
  const child = spawn(
    binary,
    ["workflow", "serve", "--skills", skills, bundle],
    {env, stdio: ["ignore", "pipe", "inherit"]},
  );
  const lines = createInterface({input: child.stdout});
  const token = await new Promise<string>((done, fail) => {
    lines.once("line", (line) => done(line.trim()));
    child.once("exit", (code) =>
      fail(
        new Error(`serve ended with ${String(code)} before it printed its URL`),
      ),
    );
  });
  return {process: child, token, base: new URL(token).origin};
}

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
  `${delivery}/commit-message`,
  `${delivery}/pull-request`,
  `${delivery}/comments/laza`,
  "/close-out",
];
// The pages of a bundle whose latest read fails: each shows the last valid
// read under the out-of-date banner, and the findings page lists the
// findings of the failing read.
const outOfDatePages = ["/", "/plan", "/findings/"];
// A bundle that no read found valid has only its findings page.
const neverValidPages = ["/", "/findings/"];

/** Checks the page against the success criteria of WCAG 2.2 AA. */
async function audit(page: Page, label: string): Promise<void> {
  const result = await new AxeBuilder({page}).withTags(tags).analyze();
  const found = result.violations.map(
    (v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`,
  );
  expect(found, label).toEqual([]);
  expect(
    result.passes.map((rule) => rule.id),
    label,
  ).toContain("color-contrast");
}

/** Opens a viewer page, waits for its live controls and checks it. */
async function auditPage(
  page: Page,
  url: string,
  label: string,
): Promise<void> {
  const response = await page.goto(url);
  expect(response?.status(), label).toBe(200);
  await page.locator("[data-live]:not([hidden])").waitFor();
  await audit(page, label);
}

/** The bundle a named case serves: the family and the example as they are, and order-refunds with the documents it lacks. */
async function bundleOf(
  name: "order-refunds" | "shop" | "saved-searches",
  root: string,
): Promise<string> {
  if (name === "shop") return join(fixtures, "shop");
  if (name === "saved-searches") return example;
  return richBundle(await mkdtemp(join(root, "bundle-")));
}

describe("the pages of the workflow viewer", () => {
  let root: string;
  let browser: Browser;
  const viewers: Viewer[] = [];

  beforeAll(async () => {
    root = await mkdtemp(join(tmpdir(), "agent-cli-accessibility-"));
    browser = await chromium.launch({headless: true});
  });

  afterAll(async () => {
    await browser.close();
    for (const v of viewers) v.process.kill("SIGINT");
    await rm(root, {recursive: true, force: true});
  });

  /** Serves the bundle and opens a session in the color scheme. */
  async function open(
    bundle: string,
    scheme: "light" | "dark",
  ): Promise<{viewer: Viewer; page: Page; close: () => Promise<void>}> {
    const viewer = await serve(bundle, await mkdtemp(join(root, "home-")));
    viewers.push(viewer);
    const context = await browser.newContext({colorScheme: scheme});
    const page = await context.newPage();
    await page.goto(viewer.token);
    return {viewer, page, close: () => context.close()};
  }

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
      const next = await serve(
        join(fixtures, "shop"),
        await mkdtemp(join(root, "home-")),
      );
      viewers.push(next);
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
    ] as const) {
      it(
        `have no axe violation in ${name} in the ${scheme} color scheme`,
        {timeout: 180_000},
        async () => {
          const bundle = await bundleOf(name, root);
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
        const bundle = await brokenBundle(await mkdtemp(join(root, "bundle-")));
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
        const bundle = await brokenBundle(await mkdtemp(join(root, "bundle-")));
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
        const stranger = await browser.newContext({colorScheme: scheme});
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
