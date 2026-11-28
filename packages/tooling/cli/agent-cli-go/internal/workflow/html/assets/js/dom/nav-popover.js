// Closes the navigation of the page when the reader follows one of its
// links to a part of the same page, so the part is in view and not behind
// the navigation. The page marks the navigation with data-nav. A link to
// another page loads that page, which starts with the navigation closed.
// Without this behavior the reader closes the navigation with the button,
// with Escape or with a press outside it.

/**
 * @param {{root: ParentNode}} ports
 */
export function navPopover({root}) {
  const nav = /** @type {HTMLElement | null} */ (
    root.querySelector("[data-nav]")
  );
  if (!nav) {
    return;
  }
  nav.addEventListener("click", (event) => {
    const at = /** @type {Partial<Element> | null} */ (event.target);
    const link = at?.closest?.("a[href^='#']");
    if (link && nav.matches(":popover-open")) {
      nav.hidePopover();
    }
  });
}
