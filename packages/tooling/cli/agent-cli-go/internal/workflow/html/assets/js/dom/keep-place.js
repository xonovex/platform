// Follows a link to another view of the same page in place, so the reader
// keeps the place: the page marks such a link with data-keep-place. Back and
// forward lead through the views. Without this behavior the link loads the
// page of the view.

import {follows} from "../core/update.js";

/**
 * @typedef {object} KeepPlacePorts
 * @property {ParentNode} root The page.
 * @property {EventTarget} lifecycle Tells when the reader goes through the
 * history.
 * @property {(url: string) => void} visit Shows another view of the page.
 * @property {() => void} restore Shows the view of the entry of the history.
 */

/**
 * @param {KeepPlacePorts} ports
 */
export function keepPlace({root, lifecycle, visit, restore}) {
  root.addEventListener("click", (event) => {
    const click = /** @type {MouseEvent} */ (event);
    const modified =
      click.metaKey || click.ctrlKey || click.shiftKey || click.altKey;
    const url = target(click)?.getAttribute("href");
    if (
      !url ||
      !follows({
        prevented: click.defaultPrevented,
        button: click.button,
        modified,
      })
    ) {
      return;
    }
    click.preventDefault();
    visit(url);
  });
  lifecycle.addEventListener("popstate", restore);
}

/**
 * The link of the click that keeps the place.
 * @param {MouseEvent} click
 * @returns {Element | null}
 */
function target(click) {
  const at = /** @type {Partial<Element> | null} */ (click.target);
  return at?.closest?.("a[data-keep-place]") ?? null;
}
