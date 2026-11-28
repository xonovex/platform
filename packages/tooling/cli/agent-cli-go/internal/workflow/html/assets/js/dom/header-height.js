// Gives the stylesheet the height of the sticky header, with the status row
// of the live updates below it, as the custom property --site-header of the
// page element: what stands below the header, and what a link brings into
// view there, then stays clear of it at each width and text size. The page
// marks the header with data-site-header. No class or attribute can hold a
// height that the browser measures, so this behavior writes the style of
// the page element, and owns that attribute.

import {own} from "./owned.js";

/**
 * @typedef {object} HeaderHeightPorts
 * @property {Document} root
 * @property {(element: Element, tell: (height: number) => void) => void} sized
 * Tells the height of the border box of the element in CSS pixels, now and
 * after each change.
 */

/**
 * @param {HeaderHeightPorts} ports
 */
export function headerHeight({root, sized}) {
  const header = root.querySelector("[data-site-header]");
  if (!header) {
    return;
  }
  const page = root.documentElement;
  own(page, "style");
  sized(header, (height) => {
    page.style.setProperty("--site-header", `${String(height)}px`);
  });
}
