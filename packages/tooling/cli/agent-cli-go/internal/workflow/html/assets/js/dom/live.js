// Shows the change when the server publishes a Snapshot that the page does
// not show. The page holds the controls under data-live, hidden until this
// behavior runs, with the URL of the event stream; a pause lasts for the
// browser tab.

import {
  advance,
  loaded,
  pauseKey,
  restored,
  storedPause,
  view,
} from "../core/live.js";

/** @import {LiveEvent} from "../core/live.js" */

/**
 * The storage of the browser tab.
 * @typedef {object} Store
 * @property {(key: string) => string | null} read
 * @property {(key: string, value: string) => void} write
 */

/**
 * An open event stream of the server.
 * @typedef {object} Stream
 * @property {(type: "change", listener: () => void) => void} addEventListener
 * @property {() => void} close
 */

/**
 * @typedef {object} LivePorts
 * @property {ParentNode} root The page.
 * @property {EventTarget} lifecycle Tells when the page hides and comes back.
 * @property {Store} store
 * @property {(url: string) => Stream} connect Opens the event stream.
 * @property {() => void} reload Loads the page again.
 */

/**
 * @param {LivePorts} ports
 */
export function liveUpdates({root, lifecycle, store, connect, reload}) {
  const controls = element(root, "[data-live]");
  const pause = element(root, "[data-live-pause]");
  const status = element(root, "[data-live-status]");
  const offer = element(root, "[data-live-reload]");
  const events = controls?.dataset.liveEvents;
  if (!controls || !pause || !status || !offer || !events) {
    return;
  }
  let state = loaded(store.read(pauseKey));
  /** @type {Stream | undefined} */
  let stream;

  const render = () => {
    const shown = view(state);
    pause.setAttribute("aria-pressed", String(shown.pressed));
    offer.hidden = !shown.offer;
    status.textContent = shown.status;
  };
  const close = () => {
    stream?.close();
    stream = undefined;
  };
  /** @param {LiveEvent} event */
  const handle = (event) => {
    const step = advance(state, event);
    state = step.state;
    if (event === "pause") {
      store.write(pauseKey, storedPause(state));
    }
    if (step.show) {
      close();
      reload();
      return;
    }
    render();
  };
  const open = () => {
    close();
    stream = connect(events);
    stream.addEventListener("change", () => handle("change"));
  };

  pause.addEventListener("click", () => handle("pause"));
  offer.addEventListener("click", () => handle("show"));
  // An open stream can keep the page out of the back/forward cache, and a
  // page that comes back from it has missed the events of its absence.
  lifecycle.addEventListener("pagehide", close);
  lifecycle.addEventListener("pageshow", (event) => {
    if (/** @type {PageTransitionEvent} */ (event).persisted) {
      state = restored(state, store.read(pauseKey));
      render();
      open();
    }
  });
  controls.hidden = false;
  render();
  open();
}

/**
 * @param {ParentNode} root
 * @param {string} selector
 * @returns {HTMLElement | null}
 */
function element(root, selector) {
  return root.querySelector(selector);
}
