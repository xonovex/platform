// Closes the navigation of the page when it must not stay over the content.
// The page marks the navigation with data-nav. The reader who follows one
// of its links to a part of the same page gets the part in view and not
// behind the navigation; a link to another page loads that page, which
// starts with the navigation closed. A window that grows to the width where
// the navigation is a column of the page shows that column again, in place
// of an open popover over it. Without this behavior the reader closes the
// navigation with the button, with Escape or with a press outside it.

/**
 * @typedef {object} NavPopoverPorts
 * @property {ParentNode} root
 * @property {(tell: () => void) => void} widened Tells when the window
 * reaches the width at which the page shows the navigation as a column.
 */

/**
 * @param {NavPopoverPorts} ports
 */
export function navPopover({root, widened}) {
  const nav = /** @type {HTMLElement | null} */ (
    root.querySelector("[data-nav]")
  );
  if (!nav) {
    return;
  }
  const close = () => {
    if (nav.matches(":popover-open")) {
      nav.hidePopover();
    }
  };
  nav.addEventListener("click", (event) => {
    const at = /** @type {Partial<Element> | null} */ (event.target);
    if (at?.closest?.("a[href^='#']")) {
      close();
    }
  });
  // The wide layout has no column: its navigation is a popover at every
  // width, and stays open.
  if (nav.matches("[data-nav='column']")) {
    widened(close);
  }
}
