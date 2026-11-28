// Shows the change when the server publishes a Snapshot that the page does
// not show. The page holds the pause button, with its name under
// data-live-label, and the status row under data-live, hidden until this
// behavior runs, with the URL of the event stream; a pause lasts for the
// browser tab. The button says the action in data-live-action, which picks
// its icon. The status line is the one
// live region of the page, so it also says what an update of another
// behavior announces.

import {
  advance,
  loaded,
  pauseKey,
  restored,
  storedPause,
  updated,
  view,
} from "../core/live.js";
import {timeOfDayIn} from "../core/relative-time.js";

/** @import {LiveEvent} from "../core/live.js" */
/** @import {Shown} from "./update.js" */

/**
 * The storage of the browser tab.
 * @typedef {object} Store
 * @property {(key: string) => string | null} read
 * @property {(key: string, value: string) => void} write
 */

/**
 * An open event stream of the server. The data of a change event is the
 * version that the server published.
 * @typedef {object} Stream
 * @property {(type: "change", listener: (event: {data: string}) => void) => void} addEventListener
 * @property {() => void} close
 */

/**
 * @typedef {object} LivePorts
 * @property {Document} root The page.
 * @property {EventTarget} lifecycle Tells when the page hides and comes back.
 * @property {Store} store
 * @property {{now: () => number}} clock
 * @property {string} timeZone The time zone of the reader.
 * @property {(url: string) => Stream} connect Opens the event stream.
 * @property {() => void} refresh Shows the latest page of the server.
 * @property {(listener: (shown: Shown) => void) => void} watch Tells of
 * every update of the page.
 */

/**
 * @param {LivePorts} ports
 */
export function liveUpdates(ports) {
  const {root, lifecycle, store, clock, connect, refresh, watch} = ports;
  const controls = element(root, "[data-live]");
  const pause = element(root, "[data-live-pause]");
  const label = element(root, "[data-live-label]");
  const status = element(root, "[data-live-status]");
  const offer = element(root, "[data-live-show]");
  if (!controls || !pause || !label || !status || !offer) {
    return;
  }
  const timeOfDay = timeOfDayIn(ports.timeZone);
  const shown = () => root.documentElement.dataset.version ?? "";
  let state = loaded(store.read(pauseKey));
  /** @type {Stream | undefined} */
  let stream;

  const render = () => {
    const controlsSay = view(state, shown());
    pause.dataset.liveAction = controlsSay.action;
    if (label.textContent !== controlsSay.label) {
      label.textContent = controlsSay.label;
    }
    offer.hidden = !controlsSay.offer;
    // A live region that gets the text it has can say it again.
    if (status.textContent !== controlsSay.status) {
      status.textContent = controlsSay.status;
    }
  };
  const close = () => {
    stream?.close();
    stream = undefined;
  };
  /** @param {LiveEvent} event */
  const handle = (event) => {
    const step = advance(state, event, shown());
    state = step.state;
    if (event.type === "pause") {
      store.write(pauseKey, storedPause(state));
    }
    render();
    if (step.show) {
      refresh();
    }
  };
  // A morph gives the page the URL of the stream of its new version, so the
  // behavior reads the URL each time it opens the stream.
  const open = () => {
    close();
    const events = controls.dataset.liveEvents;
    if (!events) {
      return;
    }
    stream = connect(events);
    stream.addEventListener("change", ({data}) => {
      handle({type: "change", version: data});
    });
  };

  pause.addEventListener("click", () => {
    handle({type: "pause"});
  });
  offer.addEventListener("click", () => {
    handle({type: "show"});
  });
  // Only an update for a change of the server counts its rows: another view
  // of the page differs in every row.
  watch(({cause, marked, notes}) => {
    state = updated(state, {
      at: timeOfDay(clock.now()),
      rows: cause === "refresh" ? marked.length : 0,
      notes,
    });
    render();
  });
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
  pause.hidden = false;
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
