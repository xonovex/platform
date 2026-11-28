// Marks in the outline of a page the part that the reader has in view. The
// page marks the list of the outline with data-outline, and each of its
// links leads to a part of the same page. The mark is aria-current with the
// value location on each link to that part, which the page says this
// behavior owns. The navigation is one element in the side column and in
// the popover, so the mark shows in both. Without this behavior the outline
// is a list of links.

import {partInView, partNamed} from "../core/outline.js";

/** @import {Place, Scroll} from "../core/outline.js" */

const mark = "aria-current";

/**
 * @typedef {object} OutlinePorts
 * @property {Document} root
 * @property {(listener: () => void) => void} watch Tells of every update of
 * the page.
 * @property {(tell: () => void) => void} moved Tells when the reader scrolls
 * the page, the window changes its size or the address names another part.
 * @property {(run: () => void) => void} frame Runs before the next paint.
 * @property {(element: Element) => Omit<Place, "id"> | null} place Where the
 * element is in the window, or null for an element that is not shown.
 * @property {() => Scroll} scroll
 * @property {() => string} hash The fragment of the address of the page
 * with its number sign, or the empty string.
 */

/**
 * @param {OutlinePorts} ports
 */
export function outlineMark({root, watch, moved, frame, place, scroll, hash}) {
  /** @type {HTMLAnchorElement[]} */
  let links = [];
  /** @type {Map<string, Element>} */
  let parts = new Map();
  // The links of the outline and the parts that they lead to, as the page
  // has them now.
  const find = () => {
    links = [
      .../** @type {NodeListOf<HTMLAnchorElement>} */ (
        root.querySelectorAll("[data-outline] a[href^='#']")
      ),
    ];
    const ids = new Set(links.map((link) => partOf(link)));
    parts = new Map();
    for (const element of root.querySelectorAll("[id]")) {
      if (ids.has(element.id)) {
        parts.set(element.id, element);
      }
    }
  };
  const read = () => {
    /** @type {Place[]} */
    const places = [];
    for (const [id, part] of parts) {
      const at = place(part);
      if (at) {
        places.push({id, ...at});
      }
    }
    const current = partInView(places, scroll(), partNamed(hash()));
    for (const link of links) {
      if (partOf(link) === current) {
        link.setAttribute(mark, "location");
      } else {
        link.removeAttribute(mark);
      }
    }
  };
  // The places are read one time for each paint, however often the page
  // tells of a scroll.
  let waiting = false;
  const later = () => {
    if (!waiting) {
      waiting = true;
      frame(() => {
        waiting = false;
        read();
      });
    }
  };
  find();
  read();
  moved(later);
  watch(() => {
    find();
    later();
  });
}

/**
 * The id of the part that the link leads to.
 * @param {HTMLAnchorElement} link
 * @returns {string}
 */
function partOf(link) {
  return partNamed(link.hash);
}
