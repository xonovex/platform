// The composition root of the scripts of a page. It alone reaches the
// globals of the browser: it builds the ports and hands them to each
// behavior. A behavior that fails reports its error and stops alone, so the
// others still run. Without this script the page is complete as the server
// rendered it.

import {disclosureMemory} from "./dom/disclosure.js";
import {liveUpdates} from "./dom/live.js";
import {relativeTimes} from "./dom/relative-time.js";

const {document, location} = globalThis;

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

const behaviors = [
  () => disclosureMemory({root: document, store, path: location.pathname}),
  () =>
    relativeTimes({
      root: document,
      clock,
      timeZone: new Intl.DateTimeFormat().resolvedOptions().timeZone,
    }),
  () =>
    liveUpdates({
      root: document,
      lifecycle: globalThis,
      store,
      connect: (url) => new globalThis.EventSource(url),
      reload: () => location.reload(),
    }),
];

for (const start of behaviors) {
  try {
    start();
  } catch (error) {
    globalThis.console.error(error);
  }
}
