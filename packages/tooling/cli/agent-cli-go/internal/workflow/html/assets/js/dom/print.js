// Opens every closed disclosure while the browser prints the page, and
// closes them after it, in a browser whose stylesheet cannot show the
// content of a closed disclosure on paper. A disclosure that this behavior
// opens is held open, which is no choice of the reader.

import {holdOpen, letGo} from "./disclosure.js";

/**
 * @typedef {object} PrintPorts
 * @property {ParentNode} root The page.
 * @property {{
 *   addEventListener: (
 *     type: "beforeprint" | "afterprint",
 *     listener: () => void,
 *   ) => void,
 * }} lifecycle Tells when the browser starts and ends a print of the page.
 * @property {boolean} styled Whether the stylesheet shows the content of a
 * closed disclosure on paper.
 */

/**
 * @param {PrintPorts} ports
 */
export function printOpen({root, lifecycle, styled}) {
  if (styled) {
    return;
  }
  // The disclosures that this print opened.
  /** @type {HTMLDetailsElement[]} */
  let opened = [];
  lifecycle.addEventListener("beforeprint", () => {
    opened = [
      ...root.querySelectorAll(
        /** @type {"details"} */ ("details:not([open])"),
      ),
    ];
    for (const details of opened) {
      holdOpen(details);
    }
  });
  lifecycle.addEventListener("afterprint", () => {
    for (const details of opened) {
      letGo(details);
    }
    opened = [];
  });
}
