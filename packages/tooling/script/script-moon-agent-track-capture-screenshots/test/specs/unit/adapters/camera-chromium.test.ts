import {afterEach, describe, expect, it, vi} from "vitest";
import {startCamera} from "../../../../src/adapters/camera-chromium.js";

const mocks = vi.hoisted(() => ({launch: vi.fn()}));

vi.mock("playwright-core", () => ({chromium: {launch: mocks.launch}}));

const settings = {
  viewport: {width: 1280, height: 800},
  deviceScaleFactor: 2,
  timezone: "UTC",
  clock: "2026-11-28T12:00:00Z",
  ready: "[data-ready]",
  hidden: ".footer",
};

const fakePage = () => {
  const element = {screenshot: vi.fn(), waitFor: vi.fn()};
  return {
    element,
    setContent: vi.fn(),
    goto: vi.fn(),
    waitForFunction: vi.fn(),
    locator: vi.fn(() => element),
    screenshot: vi.fn(),
    close: vi.fn(),
  };
};

const fakeBrowser = () => {
  const page = fakePage();
  const context = {
    clock: {setFixedTime: vi.fn()},
    newPage: vi.fn(() => Promise.resolve(page)),
    close: vi.fn(),
  };
  const browser = {
    newPage: vi.fn(() => Promise.resolve(page)),
    newContext: vi.fn(() => Promise.resolve(context)),
    close: vi.fn(),
  };
  mocks.launch.mockResolvedValue(browser);
  return {browser, context, page};
};

afterEach(() => {
  vi.clearAllMocks();
});

describe("startCamera", () => {
  it("launches a headless browser and closes it", async () => {
    const {browser} = fakeBrowser();

    const camera = await startCamera(settings);
    await camera.close();

    expect(mocks.launch).toHaveBeenCalledWith({headless: true});
    expect(browser.close).toHaveBeenCalledOnce();
  });

  it("photographs an element of an HTML document on a transparent background", async () => {
    const {browser, page} = fakeBrowser();
    const camera = await startCamera(settings);

    await camera.photographHtml("<p>text</p>", ".window", "/images/a.png");

    expect(browser.newPage).toHaveBeenCalledWith({deviceScaleFactor: 2});
    expect(page.setContent).toHaveBeenCalledWith("<p>text</p>");
    expect(page.waitForFunction.mock.calls).toEqual([
      ['document.fonts.status === "loaded"'],
    ]);
    expect(page.locator).toHaveBeenCalledWith(".window");
    expect(page.element.screenshot).toHaveBeenCalledWith({
      path: "/images/a.png",
      omitBackground: true,
    });
    expect(page.close).toHaveBeenCalledOnce();
  });

  it("photographs each page of a site at rest, at a fixed instant, without the hidden elements", async () => {
    const {browser, context, page} = fakeBrowser();
    const camera = await startCamera(settings);

    await camera.photographSite("https://site/?token=secret", [
      {url: "https://site/", file: "/images/a.png", fullPage: false},
      {url: "https://site/flow/", file: "/images/b.png", fullPage: true},
    ]);

    expect(browser.newContext).toHaveBeenCalledWith({
      colorScheme: "light",
      viewport: {width: 1280, height: 800},
      deviceScaleFactor: 2,
      timezoneId: "UTC",
      bypassCSP: true,
    });
    expect(context.clock.setFixedTime).toHaveBeenCalledWith(
      "2026-11-28T12:00:00Z",
    );
    expect(page.goto.mock.calls).toEqual([
      ["https://site/?token=secret"],
      ["https://site/"],
      ["https://site/flow/"],
    ]);
    expect(page.locator).toHaveBeenCalledWith("[data-ready]");
    expect(page.waitForFunction.mock.calls).toEqual([
      ['document.fonts.status === "loaded"'],
      ["document.getAnimations().length === 0"],
      ['document.fonts.status === "loaded"'],
      ["document.getAnimations().length === 0"],
    ]);
    expect(page.screenshot.mock.calls).toEqual([
      [
        {
          path: "/images/a.png",
          fullPage: false,
          style: ".footer { visibility: hidden; }",
        },
      ],
      [
        {
          path: "/images/b.png",
          fullPage: true,
          style: ".footer { visibility: hidden; }",
        },
      ],
    ]);
    expect(context.close).toHaveBeenCalledOnce();
  });
});
