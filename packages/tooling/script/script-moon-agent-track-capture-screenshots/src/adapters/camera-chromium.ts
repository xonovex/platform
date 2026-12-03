import {chromium, type Page} from "playwright-core";
import type {Camera} from "../ports.js";

export interface CameraSettings {
  readonly viewport: {readonly width: number; readonly height: number};
  readonly deviceScaleFactor: number;
  readonly timezone: string;
  /** The fixed instant of the clock of each page, as an ISO 8601 string. */
  readonly clock: string;
  /** The selector that shows once a page is ready. */
  readonly ready: string;
  /** The selector of the elements that the images leave out. */
  readonly hidden: string;
}

export interface ChromiumCamera extends Camera {
  readonly close: () => Promise<void>;
}

// The browser evaluates these expressions, so they name its document.
const fontsLoaded = 'document.fonts.status === "loaded"';
const atRest = "document.getAnimations().length === 0";

const waitFor = async (page: Page, expression: string): Promise<void> => {
  await page.waitForFunction(expression);
};

/** Starts the headless Chromium of the development shell. */
export const startCamera = async (
  settings: CameraSettings,
): Promise<ChromiumCamera> => {
  const browser = await chromium.launch({headless: true});
  return {
    photographHtml: async (html, selector, file) => {
      const page = await browser.newPage({
        deviceScaleFactor: settings.deviceScaleFactor,
      });
      try {
        await page.setContent(html);
        await waitFor(page, fontsLoaded);
        await page
          .locator(selector)
          .screenshot({path: file, omitBackground: true});
      } finally {
        await page.close();
      }
    },
    photographSite: async (entry, shots) => {
      const context = await browser.newContext({
        colorScheme: "light",
        viewport: settings.viewport,
        deviceScaleFactor: settings.deviceScaleFactor,
        timezoneId: settings.timezone,
        // The policy of the viewer refuses the style that hides elements.
        bypassCSP: true,
      });
      try {
        await context.clock.setFixedTime(settings.clock);
        const page = await context.newPage();
        await page.goto(entry);
        // One page at a time: the shots share the page and its session.
        for (const shot of shots) {
          await page.goto(shot.url);
          await page.locator(settings.ready).waitFor();
          await waitFor(page, fontsLoaded);
          await waitFor(page, atRest);
          await page.screenshot({
            path: shot.file,
            fullPage: shot.fullPage,
            style: `${settings.hidden} { visibility: hidden; }`,
          });
        }
      } finally {
        await context.close();
      }
    },
    close: () => browser.close(),
  };
};
