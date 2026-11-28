import {spawn, type ChildProcess} from "node:child_process";
import {cp, mkdtemp, rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {basename, join, resolve} from "node:path";
import {createInterface} from "node:readline";
import {AxeBuilder} from "@axe-core/playwright";
import {chromium, type Browser, type Locator, type Page} from "playwright-core";
import {expect} from "vitest";

// The success criterion of WCAG 2.2 AA that axe-core can check, and the
// earlier levels that it includes.
const tags = ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"];
const project = resolve(import.meta.dirname, "..", "..", "..", "..");
export const fixtures = join(
  project,
  "internal",
  "workflow",
  "workflowtest",
  "testdata",
  "plans",
);
export const plugin = resolve(
  project,
  "..",
  "..",
  "..",
  "runtime",
  "plugin",
  "plugin-workflow",
);
const skills = join(plugin, "skills");

export type Scheme = "light" | "dark";

export interface Viewer {
  process: ChildProcess;
  token: string;
  base: string;
}

/** Starts workflow serve on the bundle with a home of its own. */
export async function serve(bundle: string, home: string): Promise<Viewer> {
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

/**
 * The name of the button that pauses and resumes the live updates: the
 * button names the action that it performs, so its name changes with it.
 */
export const liveUpdates = /^(Pause|Resume) live updates$/;

/** Checks the page against the success criteria of WCAG 2.2 AA. */
export async function audit(page: Page, label: string): Promise<void> {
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

/** Opens a viewer page and waits for the pause button of its live updates. */
export async function visit(
  page: Page,
  url: string,
  label: string,
): Promise<void> {
  const response = await page.goto(url);
  expect(response?.status(), label).toBe(200);
  await page.locator("[data-live-pause]:not([hidden])").waitFor();
}

/**
 * How far the content of the page reaches past the room that the window
 * gives it. The room is the width of the body: the page keeps the gutter of
 * the scrollbar free, and the width of the root includes that gutter while
 * no scrollbar shows.
 */
export function sideways(page: Page): Promise<number> {
  return page.evaluate(
    () =>
      document.documentElement.scrollWidth -
      document.body.getBoundingClientRect().width,
  );
}

/** Waits until no transition and no animation of the page runs. */
export async function atRest(page: Page): Promise<void> {
  await expect
    .poll(() => page.evaluate(() => document.getAnimations().length))
    .toBe(0);
}

/**
 * Waits until the disclosure has the height that it keeps: one that the
 * reader opens or closes grows or shrinks in a short transition, which the
 * page does not list with its animations.
 */
export async function settled(disclosure: Locator): Promise<void> {
  let before = -1;
  await expect
    .poll(async () => {
      const height = (await disclosure.boundingBox())?.height ?? 0;
      const same = height === before;
      before = height;
      return same;
    })
    .toBe(true);
}

/** Marks the document that the page shows now. */
export async function mark(page: Page): Promise<void> {
  await page.evaluate(() => {
    (globalThis as {marked?: boolean}).marked = true;
  });
}

/** Whether the page still shows the document that the spec marked. */
export function marked(page: Page): Promise<boolean> {
  return page.evaluate(
    () => (globalThis as {marked?: boolean}).marked === true,
  );
}

/**
 * The limit of a specification that visits every page of a bundle. A bundle
 * of the fixtures has about 25 pages, a specification visits each of them
 * one or two times, and a visit takes up to a second while other
 * specifications run.
 */
export const crawl = {timeout: 60_000};

/** Every page of the viewer that a link of the bundle leads to. */
export async function pages(page: Page, base: string): Promise<string[]> {
  const seen = new Set(["/"]);
  const queue = ["/"];
  for (let path = queue.shift(); path; path = queue.shift()) {
    await visit(page, base + path, path);
    const links = await page.$$eval("a[href]", (as) =>
      as.map((a) => a.getAttribute("href") ?? ""),
    );
    for (const href of links) {
      const url = new URL(href, base + path);
      if (url.origin !== base || url.pathname.startsWith("/_/")) continue;
      if (!seen.has(url.pathname)) {
        seen.add(url.pathname);
        queue.push(url.pathname);
      }
    }
  }
  return [...seen].toSorted();
}

/** Opens a viewer page, waits for its live controls and checks it. */
export async function auditPage(
  page: Page,
  url: string,
  label: string,
): Promise<void> {
  await visit(page, url, label);
  await audit(page, label);
}

export interface Session {
  viewer: Viewer;
  page: Page;
  close: () => Promise<void>;
}

/**
 * The browser, the temporary root and the servers of one spec file. start
 * runs in beforeAll and stop in afterAll.
 */
export interface Harness {
  readonly root: () => string;
  readonly browser: () => Browser;
  /**
   * Starts the browser. With scrollbars it draws the scrollbars of a
   * desktop, which take room in the window; without them a page has none.
   */
  start: (prefix: string, options?: {scrollbars?: boolean}) => Promise<void>;
  stop: () => Promise<void>;
  /** Starts a server of its own for the bundle. */
  serve: (bundle: string) => Promise<Viewer>;
  /** Copies the bundle below the root, so a spec can change its files. */
  copy: (bundle: string) => Promise<string>;
  /**
   * Serves the bundle and opens a session in the color scheme, and in the
   * time zone when the options name one.
   */
  open: (
    bundle: string,
    scheme: Scheme,
    options?: {javaScript?: boolean; phone?: boolean; timezone?: string},
  ) => Promise<Session>;
}

export function harness(): Harness {
  let root: string | undefined;
  let browser: Browser | undefined;
  const viewers: Viewer[] = [];
  const need = <T>(value: T | undefined): T => {
    if (value === undefined) throw new Error("the harness has not started");
    return value;
  };
  const self: Harness = {
    root: () => need(root),
    browser: () => need(browser),
    async start(prefix, options) {
      root = await mkdtemp(join(tmpdir(), prefix));
      browser = await chromium.launch({
        headless: true,
        ...(options?.scrollbars && {ignoreDefaultArgs: ["--hide-scrollbars"]}),
      });
    },
    async stop() {
      await browser?.close();
      for (const v of viewers) v.process.kill("SIGINT");
      if (root) await rm(root, {recursive: true, force: true});
    },
    async serve(bundle) {
      const viewer = await serve(
        bundle,
        await mkdtemp(join(need(root), "home-")),
      );
      viewers.push(viewer);
      return viewer;
    },
    async copy(bundle) {
      const copy = join(
        await mkdtemp(join(need(root), "bundle-")),
        basename(bundle),
      );
      await cp(bundle, copy, {recursive: true});
      return copy;
    },
    async open(bundle, scheme, options) {
      const viewer = await self.serve(bundle);
      // A phone is the narrowest common screen, held upright, with touch.
      const context = await need(browser).newContext({
        colorScheme: scheme,
        javaScriptEnabled: options?.javaScript ?? true,
        ...(options?.timezone && {timezoneId: options.timezone}),
        ...(options?.phone && {
          viewport: {width: 320, height: 640},
          isMobile: true,
          hasTouch: true,
        }),
      });
      const page = await context.newPage();
      await page.goto(viewer.token);
      return {viewer, page, close: () => context.close()};
    },
  };
  return self;
}
