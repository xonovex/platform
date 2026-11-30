// The composition root of the scripts of a page. It alone reaches the
// globals of the browser: it builds the ports and hands them to each
// behavior. A behavior that fails reports its error and stops alone, so the
// others still run. Without this script the page is complete as the server
// rendered it.

import {served} from "./core/filter.js";
import {changeMarks} from "./dom/change-mark.js";
import {disclosureMemory} from "./dom/disclosure.js";
import {listFilter} from "./dom/filter.js";
import {headerHeight} from "./dom/header-height.js";
import {keepPlace} from "./dom/keep-place.js";
import {liveUpdates} from "./dom/live.js";
import {navPopover} from "./dom/nav-popover.js";
import {neighbors} from "./dom/neighbors.js";
import {outlineMark} from "./dom/outline.js";
import {printOpen} from "./dom/print.js";
import {relativeTimes} from "./dom/relative-time.js";
import {sideColumn} from "./dom/side-column.js";
import {twinTarget} from "./dom/twin.js";
import {pageUpdates} from "./dom/update.js";

const {document, location, history} = globalThis;

// The storage of the browser tab. A browser that refuses the storage keeps
// nothing, and each behavior then starts from what the server rendered.
const store = {
  /** @param {string} key */
  read(key) {
    try {
      return globalThis.sessionStorage.getItem(key);
    } catch {
      return null;
    }
  },
  /**
   * @param {string} key
   * @param {string} value
   */
  write(key, value) {
    try {
      globalThis.sessionStorage.setItem(key, value);
    } catch {
      // The choice then lasts for this page only.
    }
  },
};

const clock = {
  now: () => Date.now(),
  /**
   * @param {number} delay
   * @param {() => void} run
   */
  after(delay, run) {
    globalThis.setTimeout(run, delay);
  },
};

const timeZone = new Intl.DateTimeFormat().resolvedOptions().timeZone;

/**
 * Tells of the size of the border box of an element, now and after each
 * change.
 * @param {Element} element
 * @param {(height: number) => void} tell The height in CSS pixels.
 */
const sized = (element, tell) => {
  new globalThis.ResizeObserver((entries) => {
    const size = entries.at(-1)?.borderBoxSize[0];
    if (size) {
      tell(size.blockSize);
    }
  }).observe(element);
};

// The updates of the page in place. Each behavior that changes the page, or
// that reads it, hears of an update through watch.
const {refresh, visit, restore, watch} = pageUpdates({
  page: document,
  location,
  history,
  fetch: (url, signal) =>
    globalThis.fetch(url, {
      cache: "no-store",
      credentials: "same-origin",
      headers: {Accept: "text/html"},
      signal,
    }),
  stopper: () => new globalThis.AbortController(),
  parse: (html) =>
    new globalThis.DOMParser().parseFromString(html, "text/html"),
  resolve: (url) => new globalThis.URL(url, location.href),
  served,
  report: (error) => {
    globalThis.console.error(error);
  },
});

// The hook from the filter of the lists to the outline: the filter gives
// the parts that it hides, and the outline hears of them.
const hiddenParts = hook();

const behaviors = [
  () =>
    disclosureMemory({
      root: document,
      store,
      path: location.pathname,
      watch,
      narrow: () => globalThis.matchMedia("(max-width: 639.98px)").matches,
    }),
  () => relativeTimes({root: document, clock, timeZone, watch}),
  () =>
    changeMarks({
      watch,
      sight: (seen) =>
        new globalThis.IntersectionObserver((entries) => {
          for (const entry of entries) {
            if (entry.isIntersecting) {
              seen(entry.target);
            }
          }
        }),
      clock,
    }),
  () =>
    liveUpdates({
      root: document,
      lifecycle: globalThis,
      store,
      clock,
      timeZone,
      connect: (url) => new globalThis.EventSource(url),
      refresh,
      watch,
    }),
  () => headerHeight({root: document, sized}),
  () =>
    sideColumn({
      root: document,
      sized,
      resized: (tell) => {
        globalThis.addEventListener("resize", tell);
      },
      room: (element) =>
        document.documentElement.clientHeight -
        Number.parseFloat(globalThis.getComputedStyle(element).scrollMarginTop),
      watch,
    }),
  () => keepPlace({root: document, lifecycle: globalThis, visit, restore}),
  () =>
    listFilter({
      root: document,
      address: {
        read: () => location.search,
        // A browser that limits how often a page changes its address drops
        // a change; the next one holds what the reader asks then.
        write: (search) => {
          try {
            history.replaceState(
              history.state,
              "",
              location.pathname + search + location.hash,
            );
          } catch (error) {
            globalThis.console.error(error);
          }
        },
      },
      lifecycle: globalThis,
      clock,
      watch,
      hides: hiddenParts.tell,
    }),
  () =>
    navPopover({
      root: document,
      widened: (tell) => {
        globalThis
          .matchMedia("(min-width: 960px)")
          .addEventListener("change", (event) => {
            if (event.matches) {
              tell();
            }
          });
      },
    }),
  () =>
    outlineMark({
      root: document,
      watch,
      moved: (tell) => {
        globalThis.addEventListener("scroll", tell, {passive: true});
        globalThis.addEventListener("resize", tell);
        globalThis.addEventListener("hashchange", tell);
      },
      frame: (run) => {
        globalThis.requestAnimationFrame(run);
      },
      place: (element) =>
        element.getClientRects().length === 0
          ? null
          : {
              top: element.getBoundingClientRect().top,
              line: Number.parseFloat(
                globalThis.getComputedStyle(element).scrollMarginTop,
              ),
            },
      scroll: () => {
        const page = document.documentElement;
        return {
          height: page.clientHeight,
          above: globalThis.scrollY,
          below: page.scrollHeight - page.clientHeight - globalThis.scrollY,
        };
      },
      hash: () => location.hash,
      hidden: hiddenParts.hear,
    }),
  () => neighbors({root: document, watch}),
  () =>
    printOpen({
      root: document,
      lifecycle: globalThis,
      styled: globalThis.CSS.supports("selector(::details-content)"),
    }),
  () =>
    twinTarget({
      root: document,
      lifecycle: globalThis,
      hash: () => location.hash,
    }),
];

for (const start of behaviors) {
  try {
    start();
  } catch (error) {
    globalThis.console.error(error);
  }
}

/**
 * A hook from one behavior to another for parts of the page: what the one
 * tells, each listener of the other hears, and a listener that comes later
 * hears what the one told last, so the order in which the behaviors start
 * does not matter. A listener that fails reports its error, and the others
 * still hear.
 * @returns {{
 *   tell: (parts: readonly Element[]) => void,
 *   hear: (listener: (parts: readonly Element[]) => void) => void,
 * }}
 */
function hook() {
  /** @type {((parts: readonly Element[]) => void)[]} */
  const listeners = [];
  /** @type {readonly Element[]} */
  let last = [];
  /**
   * @param {(parts: readonly Element[]) => void} listener
   */
  const send = (listener) => {
    try {
      listener(last);
    } catch (error) {
      globalThis.console.error(error);
    }
  };
  return {
    tell(parts) {
      last = parts;
      for (const listener of listeners) {
        send(listener);
      }
    },
    hear(listener) {
      listeners.push(listener);
      send(listener);
    },
  };
}
