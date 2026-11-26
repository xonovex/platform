import {spawn, type ChildProcess} from "node:child_process";
import {cp, mkdir, mkdtemp, rm, writeFile} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join, resolve} from "node:path";
import {createInterface} from "node:readline";
import {AxeBuilder} from "@axe-core/playwright";
import {chromium, type Browser} from "playwright-core";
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
const skills = resolve(
  project,
  "..",
  "..",
  "..",
  "runtime",
  "plugin",
  "plugin-workflow",
  "skills",
);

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

  for (const scheme of ["light", "dark"] as const) {
    for (const [name, pages] of [
      ["order-refunds", bundlePages],
      ["shop", familyPages],
    ] as const) {
      it(
        `have no axe violation in ${name} in the ${scheme} color scheme`,
        {timeout: 180_000},
        async () => {
          const bundle =
            name === "shop"
              ? join(fixtures, "shop")
              : await richBundle(await mkdtemp(join(root, "bundle-")));
          const viewer = await serve(
            bundle,
            await mkdtemp(join(root, "home-")),
          );
          viewers.push(viewer);
          const context = await browser.newContext({colorScheme: scheme});
          const page = await context.newPage();
          await page.goto(viewer.token);
          for (const path of pages) {
            const response = await page.goto(viewer.base + path);
            expect(response?.status(), path).toBe(200);
            await page.locator("[data-live]:not([hidden])").waitFor();
            const result = await new AxeBuilder({page})
              .withTags(tags)
              .analyze();
            const found = result.violations.map(
              (v) =>
                `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`,
            );
            expect(found, `${scheme} ${path}`).toEqual([]);
            expect(
              result.passes.map((rule) => rule.id),
              `${scheme} ${path}`,
            ).toContain("color-contrast");
          }
          await context.close();
        },
      );
    }
  }
});
