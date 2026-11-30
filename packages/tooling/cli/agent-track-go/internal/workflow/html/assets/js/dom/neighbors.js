// Marks the neighbors of a box of a drawing while the reader points at the
// box or while the box shows the focus of the keyboard, so the styles let
// them stand out. The page marks a drawing with data-neighbors, a box with
// data-box and an id, and a line with data-from and data-to, which hold the
// ids of its boxes. The mark is data-near: on the box, on each line to or
// from it and on the box at the other end of each of those lines. An update
// of the page takes the marks away, so the behavior marks again after it.
// Without this behavior the drawing shows no neighbors, and the focus view
// of a box shows them.

import {neighborsOf} from "../core/neighbors.js";

const mark = "data-near";

/**
 * @typedef {object} NeighborsPorts
 * @property {Document} root
 * @property {(listener: () => void) => void} watch Tells of every update of
 * the page.
 */

/**
 * @param {NeighborsPorts} ports
 */
export function neighbors({root, watch}) {
  /** @type {Element | null} */
  let pointed = null;
  /** @type {Element | null} */
  let focused = null;
  /** @type {Element[]} */
  let marked = [];
  const show = () => {
    for (const element of marked) {
      element.removeAttribute(mark);
    }
    marked = [];
    const box = [pointed, focused].find((at) => at?.isConnected);
    const drawing = box?.closest("[data-neighbors]");
    if (!box || !drawing) {
      return;
    }
    const lines = [
      .../** @type {NodeListOf<SVGElement>} */ (
        drawing.querySelectorAll("[data-from][data-to]")
      ),
    ];
    const near = neighborsOf(
      lines.map((line) => ({
        from: line.dataset.from ?? "",
        to: line.dataset.to ?? "",
      })),
      box.id,
    );
    marked = [
      box,
      ...near.lines.flatMap((at) => lines[at] ?? []),
      ...[...drawing.querySelectorAll("[data-box]")].filter((other) =>
        near.boxes.has(other.id),
      ),
    ];
    for (const element of marked) {
      element.setAttribute(mark, "");
    }
  };
  /**
   * @param {Element | null} box The box that the reader points at.
   */
  const point = (box) => {
    if (box !== pointed) {
      pointed = box;
      show();
    }
  };
  // A finger points at a box only to follow its link.
  root.addEventListener("pointerover", (event) => {
    const {pointerType, target} = /** @type {PointerEvent} */ (event);
    if (pointerType !== "touch") {
      point(boxOf(target));
    }
  });
  root.addEventListener("pointerout", (event) => {
    if (/** @type {PointerEvent} */ (event).relatedTarget === null) {
      point(null);
    }
  });
  // A box that a click gave the focus does not show the focus, and the
  // pointer then says what the reader looks at.
  root.addEventListener("focusin", (event) => {
    const box = boxOf(event.target);
    focused = box?.matches(":focus-visible") ? box : null;
    show();
  });
  root.addEventListener("focusout", () => {
    focused = null;
    show();
  });
  watch(show);
}

/**
 * The box of a drawing around the target of an event.
 * @param {EventTarget | null} target
 * @returns {Element | null}
 */
function boxOf(target) {
  const at = /** @type {Partial<Element> | null} */ (target);
  return at?.closest?.("[data-neighbors] [data-box]") ?? null;
}
