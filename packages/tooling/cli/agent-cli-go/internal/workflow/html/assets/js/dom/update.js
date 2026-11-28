// Updates the page in place: asks the server for a page, and when the
// answer is a page of the same build, morphs the page into it. The reader
// keeps the scroll position, and the focus stays on its element, or goes to
// the nearest element that is left of it. An answer that the page cannot
// show, and every failure, ends in a full load, so the reader never sees a
// page that is half of one and half of another. A newer request replaces
// the one that runs.

import {answers, outOfView, sameBuild} from "../core/update.js";
import {morph} from "./morph.js";
import {shownTwin} from "./twin.js";

/**
 * Why the page asks for a page: the server published a change ("refresh"),
 * the reader follows a link to another view of the page ("visit"), or the
 * reader goes back or forward to another view ("restore").
 * @typedef {"refresh" | "visit" | "restore"} Cause
 */

/**
 * What an update did to the page.
 * @typedef {object} Shown
 * @property {Cause} cause
 * @property {Element[]} marked The places of the content that changed.
 * @property {string[]} notes What the page announces.
 */

/**
 * @typedef {object} UpdatePorts
 * @property {Document} page
 * @property {Location} location
 * @property {History} history
 * @property {(url: string, signal: AbortSignal) => Promise<Response>} fetch
 * Asks the server for the page at the URL.
 * @property {() => AbortController} stopper Gives the means to stop one request.
 * @property {(html: string) => Document} parse
 * @property {(url: string) => URL} resolve Reads a URL against the URL of the page.
 * @property {(search: string) => string} served The part of a query that
 * the server reads. What a behavior keeps in the rest names no other view.
 * @property {(error: unknown) => void} report
 */

/**
 * @typedef {object} PageUpdates
 * @property {() => void} refresh Shows the latest page of the server.
 * @property {(url: string) => void} visit Shows another view of the page and
 * adds it to the history.
 * @property {() => void} restore Shows the view of the entry of the history
 * that the reader went to.
 * @property {(listener: (shown: Shown) => void) => void} watch Tells the
 * listener of every update of the page.
 */

/**
 * @typedef {object} Request
 * @property {string} url
 * @property {Cause} cause
 * @property {AbortController} stop
 */

/**
 * @param {UpdatePorts} ports
 * @returns {PageUpdates}
 */
export function pageUpdates(ports) {
  const {page, location, history, resolve} = ports;
  // The view that the address names: its path and the query that the
  // server reads.
  const viewOf = () => location.pathname + ports.served(location.search);
  /** @type {((shown: Shown) => void)[]} */
  const listeners = [];
  /** @type {Request | undefined} */
  let request;
  let view = viewOf();

  /** @param {Request} mine */
  const leave = (mine) => {
    if (mine.cause === "visit") {
      location.assign(mine.url);
    } else {
      location.reload();
    }
  };
  /** @param {Shown} shown */
  const tell = (shown) => {
    for (const listener of listeners) {
      try {
        listener(shown);
      } catch (error) {
        ports.report(error);
      }
    }
  };
  /**
   * @param {Request} mine
   * @param {Response} response
   * @param {Document} incoming
   */
  const show = ({url, cause}, response, incoming) => {
    const focus = held(page);
    const {marked, notes} = morph(page, incoming);
    const {hash} = resolve(url);
    if (cause === "visit") {
      // The URL of a response has no fragment.
      history.pushState(null, "", response.url + hash);
    }
    view = viewOf();
    refocus(page, focus, cause === "visit" ? named(page, hash) : null);
    if (cause === "visit") {
      reveal(page);
    }
    tell({cause, marked, notes});
  };
  /**
   * @param {string} url
   * @param {Cause} cause
   */
  const load = async (url, cause) => {
    request?.stop.abort();
    const mine = {url, cause, stop: ports.stopper()};
    request = mine;
    try {
      const response = await ports.fetch(url, mine.stop.signal);
      const answer = {
        ok: response.ok,
        type: response.headers.get("Content-Type") ?? "",
        asked: resolve(url).pathname,
        given: resolve(response.url).pathname,
      };
      const html = answers(answer) ? await response.text() : null;
      if (request !== mine) {
        return;
      }
      const incoming = html === null ? null : ports.parse(html);
      if (incoming && sameBuild(assetsOf(page), assetsOf(incoming))) {
        show(mine, response, incoming);
      } else {
        leave(mine);
      }
    } catch {
      // A request that a newer one stopped fails too, and is not a failure.
      if (request === mine) {
        leave(mine);
      }
    } finally {
      if (request === mine) {
        request = undefined;
      }
    }
  };

  return {
    // A change during a request for another view does not take the reader
    // back to the view of the address: the request for the view runs again.
    refresh: () =>
      void load(request?.url ?? location.href, request?.cause ?? "refresh"),
    visit: (url) => void load(url, "visit"),
    // Back and forward between two fragments of one view change no page.
    restore: () => {
      if (viewOf() !== view) {
        void load(location.href, "restore");
      }
    },
    watch: (listener) => {
      listeners.push(listener);
    },
  };
}

/**
 * The stylesheets and scripts that a page loads.
 * @param {Document} page
 * @returns {string[]}
 */
function assetsOf(page) {
  return Array.from(
    page.head.querySelectorAll("link[href], script[src]"),
    (asset) => asset.getAttribute("href") ?? asset.getAttribute("src") ?? "",
  );
}

/**
 * The element that holds the focus and the elements around it, from the
 * nearest. A page whose body holds the focus has none.
 * @param {Document} page
 * @returns {Element[]}
 */
function held(page) {
  /** @type {Element[]} */
  const around = [];
  for (
    let element = page.activeElement;
    element && element !== page.body;
    element = element.parentElement
  ) {
    around.push(element);
  }
  return around;
}

/**
 * The element that a fragment names, or the copy of it that the window
 * shows. An id of the pages holds characters that a selector must escape,
 * so the search compares the ids themselves.
 * @param {Document} page
 * @param {string} hash
 * @returns {Element | null}
 */
function named(page, hash) {
  try {
    const id = decodeURIComponent(hash.slice(1));
    const element = [...page.querySelectorAll("[id]")].find((e) => e.id === id);
    return element ? shownTwin(page, element) : null;
  } catch {
    return null;
  }
}

/**
 * Gives the focus a place when a morph took the element that held it out of
 * the page: the element that the new view names, or else the nearest
 * element around the old one that can hold the focus.
 * @param {Document} page
 * @param {Element[]} around
 * @param {Element | null} target
 */
function refocus(page, around, target) {
  const [first] = around;
  if (!first || first.isConnected) {
    return;
  }
  for (const element of [target, ...around]) {
    if (element?.isConnected) {
      /** @type {HTMLElement | SVGElement} */ (element).focus({
        preventScroll: true,
      });
    }
    if (page.activeElement === element) {
      return;
    }
  }
}

/**
 * Scrolls the element that holds the focus into view when another view of
 * the page put it, or a part of it, outside the window or behind the sticky
 * header.
 * @param {Document} page
 */
function reveal(page) {
  const element = page.activeElement;
  if (!element || element === page.body) {
    return;
  }
  const {clientWidth, clientHeight} = page.documentElement;
  const header = page.querySelector("[data-site-header]");
  const room = {
    top: header ? header.getBoundingClientRect().bottom : 0,
    bottom: clientHeight,
    left: 0,
    right: clientWidth,
  };
  if (outOfView(element.getBoundingClientRect(), room)) {
    element.scrollIntoView({block: "nearest", inline: "nearest"});
  }
}
