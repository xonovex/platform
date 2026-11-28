// Leads a link to a box of a drawing to the copy of the box that the window
// shows. A page lays out a drawing for more than one width and shows one of
// the layouts. The id that the links name is in the layout for the least
// width, and the copy of the box in each other layout names that id in
// data-twin. Without this behavior a link to a box brings the box into view
// only in a window that shows the layout for the least width.

import {partNamed} from "../core/outline.js";

/**
 * The copy of the element that the window shows: the element when the window
 * shows it or shows no copy of it.
 * @param {ParentNode} root
 * @param {Element} element
 * @returns {Element}
 */
export function shownTwin(root, element) {
  if (isShown(element)) {
    return element;
  }
  const twins = /** @type {NodeListOf<HTMLElement | SVGElement>} */ (
    root.querySelectorAll("[data-twin]")
  );
  for (const twin of twins) {
    if (twin.dataset.twin === element.id && isShown(twin)) {
      return twin;
    }
  }
  return element;
}

/**
 * @typedef {object} TwinPorts
 * @property {Document} root
 * @property {EventTarget} lifecycle Tells when the address names another
 * part of the page.
 * @property {() => string} hash The fragment of the address of the page
 * with its number sign, or the empty string.
 */

/**
 * @param {TwinPorts} ports
 */
export function twinTarget({root, lifecycle, hash}) {
  // The browser brought nothing into view for an element that the window
  // does not show. An id of the pages holds characters that a selector must
  // escape, so the search compares the ids themselves.
  const lead = () => {
    const id = partNamed(hash());
    const element = [...root.querySelectorAll("[id]")].find(
      (at) => at.id === id,
    );
    const twin = element && shownTwin(root, element);
    if (twin && twin !== element) {
      twin.scrollIntoView();
    }
  };
  lead();
  lifecycle.addEventListener("hashchange", lead);
}

/**
 * Whether the window shows the element.
 * @param {Element} element
 * @returns {boolean}
 */
function isShown(element) {
  return element.getClientRects().length > 0;
}
