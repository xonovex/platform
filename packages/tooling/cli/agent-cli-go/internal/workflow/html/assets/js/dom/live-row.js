// Gives the stylesheet the height of the status row of the live updates, as
// the custom property --live-row of the page element: what stands below the
// header, and what a link brings into view there, then stays clear of the
// row at each width and text size. No class or attribute can hold a height
// that the browser measures, so this behavior writes the style of the page
// element, and owns that attribute.

import {own} from "./owned.js";

/**
 * @typedef {object} LiveRowPorts
 * @property {Document} root
 * @property {(element: Element, tell: (height: number) => void) => void} sized
 * Tells the height of the border box of the element in CSS pixels, now and
 * after each change.
 */

/**
 * @param {LiveRowPorts} ports
 */
export function liveRow({root, sized}) {
  const row = root.querySelector("[data-live]");
  if (!row) {
    return;
  }
  const page = root.documentElement;
  own(page, "style");
  sized(row, (height) => {
    page.style.setProperty("--live-row", `${String(height)}px`);
  });
}
