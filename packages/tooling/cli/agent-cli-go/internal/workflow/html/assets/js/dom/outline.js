// Marks in the outline of a page the part that the reader has in view. The
// page marks the list of the outline with data-outline, and each of its
// links leads to a part of the same page. The mark is aria-current with the
// value location on each link to that part, which the page says this
// behavior owns. The navigation is one element in the side column and in
// the popover, so the mark shows in both. The page marks a column of parts
// that can stand beside the text with data-side-column: while it stands
// there, the mark stays with the text. A link to a part that a filter
// of the page hides leads nowhere: the behavior says that the link is not
// available with aria-disabled, takes it out of the order of the Tab key and
// does not follow it, until the filter shows the part again. The page says
// that this behavior owns those attributes too. Without this behavior the
// outline is a list of links.

import {partInView, partNamed} from "../core/outline.js";

/** @import {Place, Scroll} from "../core/outline.js" */

const mark = "aria-current";
const disabled = "aria-disabled";
const order = "tabindex";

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
 * @property {(tell: (parts: readonly Element[]) => void) => void} hidden
 * Tells the parts of the page that a filter hides, at each change of them.
 */

/**
 * @param {OutlinePorts} ports
 */
export function outlineMark(ports) {
  const {root, watch, moved, frame, place, scroll, hash, hidden} = ports;
  /** @type {HTMLAnchorElement[]} */
  let links = [];
  /** @type {Map<string, Element>} */
  let parts = new Map();
  /** @type {ReadonlySet<Element>} */
  let gone = new Set();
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
        places.push({id, ...at, beside: besideText(part)});
      }
    }
    const current = partInView(places, scroll(), partNamed(hash()));
    for (const link of links) {
      if (partOf(link) === current) {
        link.setAttribute(mark, "location");
      } else {
        link.removeAttribute(mark);
      }
      if (within(parts.get(partOf(link)), gone)) {
        link.setAttribute(disabled, "true");
        link.setAttribute(order, "-1");
      } else {
        link.removeAttribute(disabled);
        link.removeAttribute(order);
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
  hidden((hides) => {
    gone = new Set(hides);
    later();
  });
  root.addEventListener("click", (event) => {
    const at = /** @type {Partial<Element> | null} */ (event.target);
    if (at?.closest?.('[data-outline] a[aria-disabled="true"]')) {
      event.preventDefault();
    }
  });
}

/**
 * Whether the part stands in a column beside the text of the page: its
 * column starts where the element before the column ends, or after it.
 * @param {Element} part
 * @returns {boolean}
 */
function besideText(part) {
  const column = part.closest("[data-side-column]");
  const text = column?.previousElementSibling;
  return (
    column != null &&
    text != null &&
    text.getBoundingClientRect().right <= column.getBoundingClientRect().left
  );
}

/**
 * Whether the part is one of the hidden parts or lies in one of them.
 * @param {Element | undefined} part
 * @param {ReadonlySet<Element>} hidden
 * @returns {boolean}
 */
function within(part, hidden) {
  for (let at = part ?? null; at; at = at.parentElement) {
    if (hidden.has(at)) {
      return true;
    }
  }
  return false;
}

/**
 * The id of the part that the link leads to.
 * @param {HTMLAnchorElement} link
 * @returns {string}
 */
function partOf(link) {
  return partNamed(link.hash);
}
