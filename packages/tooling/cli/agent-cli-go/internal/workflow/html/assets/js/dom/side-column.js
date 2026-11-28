// Marks the column at the side of a document page while the whole column has
// room in the window below the sticky header. The stylesheet keeps a marked
// column in view while the document scrolls. A column that is higher than
// that room has no mark and scrolls with the page, so the reader reaches its
// end without a second scrollbar. The page marks the column with
// data-side-column. The mark is data-fits, which this behavior owns. Without
// this behavior the column scrolls with the page.

import {own} from "./owned.js";

const mark = "data-fits";

/**
 * @typedef {object} SideColumnPorts
 * @property {Document} root
 * @property {(element: Element, tell: () => void) => void} sized Tells of
 * the size of the element, now and after each change.
 * @property {(tell: () => void) => void} resized Tells of each change of the
 * size of the window.
 * @property {(element: Element) => number} room The height in CSS pixels
 * that the window has for the element below the sticky header.
 * @property {(listener: () => void) => void} watch Tells of every update of
 * the page.
 */

/**
 * @param {SideColumnPorts} ports
 */
export function sideColumn({root, sized, resized, room, watch}) {
  /** @type {Element | null} */
  let column = null;
  const fit = () => {
    if (column?.isConnected) {
      column.toggleAttribute(
        mark,
        column.getBoundingClientRect().height <= room(column),
      );
    }
  };
  const bind = () => {
    const found = root.querySelector("[data-side-column]");
    if (found && found !== column) {
      own(found, mark);
      sized(found, fit);
    }
    column = found;
    fit();
  };
  const header = root.querySelector("[data-site-header]");
  if (header) {
    sized(header, fit);
  }
  resized(fit);
  watch(bind);
  bind();
}
