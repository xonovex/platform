// Makes the page the page of a response of the server and keeps the nodes
// that stay, so the reader keeps the scroll position, the focus, a selection
// and whatever the scripts own. It reads both trees into plain descriptions,
// lets the core plan the morph, and applies the plan.

import {plan} from "../core/morph.js";

/** @import {ElementShape, Patch, Shape, Step} from "../core/morph.js" */

/**
 * @typedef {object} Morphed
 * @property {Element[]} marked The places of the content that changed.
 * @property {string[]} notes What the page announces.
 */

/**
 * One end of a selection, with the text of its node when the node is a text.
 * @typedef {object} End
 * @property {Node} node
 * @property {number} offset
 * @property {string | null} value
 */

/**
 * @typedef {object} Selected
 * @property {End} from
 * @property {End} to
 */

/**
 * A box that the reader scrolled.
 * @typedef {object} Scrolled
 * @property {Element} box
 * @property {number} left
 * @property {number} top
 */

/**
 * What a morph collects while it applies its plan.
 * @typedef {object} Work
 * @property {Element[]} marked The places of the content that changed.
 * @property {ChildNode[]} taken The children that a move took out of the
 * page and put in again.
 * @property {Selected | null} selected The selection that a move collapsed.
 */

/**
 * @param {Document} page
 * @param {Document} response
 * @returns {Morphed}
 */
export function morph(page, response) {
  const root = page.documentElement;
  const incoming = response.documentElement;
  const {patch, notes} = plan(shapeOf(root), shapeOf(incoming));
  /** @type {Work} */
  const work = {marked: [], taken: [], selected: null};
  if (patch) {
    const active = page.activeElement;
    const boxes = "moveBefore" in root ? [] : scrolled(page);
    apply(root, incoming, patch, work);
    settle(page, active, boxes, work);
  }
  return {marked: work.marked, notes};
}

/**
 * The boxes below the body that the reader scrolled. The scroll position of
 * the window is not one of them: the browser keeps it.
 * @param {Document} page
 * @returns {Scrolled[]}
 */
function scrolled(page) {
  return Array.from(page.querySelectorAll("body *"), (box) => ({
    box,
    left: box.scrollLeft,
    top: box.scrollTop,
  })).filter(({left, top}) => left !== 0 || top !== 0);
}

/**
 * Gives back what the moves took from the children that stay, when the page
 * is whole again: a read of the layout between two moves would see a page
 * that is shorter than the window and lose the scroll position of the
 * reader.
 * @param {Document} page
 * @param {Element | null} active The element that held the focus.
 * @param {ReadonlyArray<Scrolled>} boxes
 * @param {Work} work
 */
function settle(page, active, boxes, work) {
  for (const {box, left, top} of boxes) {
    if (work.taken.some((node) => node.contains(box))) {
      box.scrollTo({left, top, behavior: "instant"});
    }
  }
  const {selected} = work;
  if (selected && stands(selected.from) && stands(selected.to)) {
    page
      .getSelection()
      ?.setBaseAndExtent(
        selected.from.node,
        selected.from.offset,
        selected.to.node,
        selected.to.offset,
      );
  }
  if (active?.isConnected && page.activeElement !== active) {
    /** @type {HTMLElement | SVGElement} */ (active).focus({
      preventScroll: true,
    });
  }
}

/**
 * The selection of the reader when the node holds the whole of it.
 * @param {Document} page
 * @param {ChildNode} node
 * @returns {Selected | null}
 */
function selectedIn(page, node) {
  const selection = page.getSelection();
  if (!selection || selection.isCollapsed) {
    return null;
  }
  const {anchorNode: from, focusNode: to} = selection;
  return from && to && node.contains(from) && node.contains(to)
    ? {
        from: endAt(from, selection.anchorOffset),
        to: endAt(to, selection.focusOffset),
      }
    : null;
}

/**
 * @param {Node} node
 * @param {number} offset
 * @returns {End}
 */
function endAt(node, offset) {
  return {node, offset, value: node.nodeValue};
}

/**
 * Whether the end of a selection still names the same place: its node is in
 * the page, and the morph did not change the text that the offset counts.
 * @param {End} end
 * @returns {boolean}
 */
function stands({node, offset, value}) {
  return (
    node.isConnected &&
    node.nodeValue === value &&
    (value !== null || offset <= node.childNodes.length)
  );
}

/**
 * The children of the element that a description holds: its elements and
 * its texts.
 * @param {Element} element
 * @returns {ChildNode[]}
 */
function nodes(element) {
  return [...element.childNodes].filter(
    (node) =>
      node.nodeType === node.ELEMENT_NODE || node.nodeType === node.TEXT_NODE,
  );
}

/**
 * @param {Element} element
 * @returns {ElementShape}
 */
function shapeOf(element) {
  return {
    name: element.tagName,
    attributes: Array.from(
      element.attributes,
      ({name, value}) => /** @type {const} */ ([name, value]),
    ),
    children: nodes(element).map((node) => childShape(node)),
  };
}

/**
 * @param {ChildNode} node
 * @returns {Shape}
 */
function childShape(node) {
  return node.nodeType === node.TEXT_NODE
    ? {text: /** @type {Text} */ (node).data}
    : shapeOf(/** @type {Element} */ (node));
}

/**
 * @param {Element} element The element of the page.
 * @param {Element} incoming The element of the response.
 * @param {Patch} patch
 * @param {Work} work
 */
function apply(element, incoming, patch, work) {
  for (const [name, value] of patch.attributes) {
    if (value === null) {
      element.removeAttribute(name);
    } else {
      element.setAttribute(name, value);
    }
  }
  if (patch.marked) {
    work.marked.push(element);
  }
  if (patch.children) {
    arrange(element, incoming, patch.children, work);
  }
}

/**
 * Gives the element the children of the steps: removes the children that
 * the steps do not keep, then places each child before the one after it,
 * from the last to the first, so a child that stays is never taken out.
 * @param {Element} element
 * @param {Element} incoming
 * @param {ReadonlyArray<Step>} steps
 * @param {Work} work
 */
function arrange(element, incoming, steps, work) {
  const before = nodes(element);
  const arriving = nodes(incoming);
  const kept = new Set(
    steps.flatMap((step) => ("keep" in step ? [before[step.keep]] : [])),
  );
  for (const node of before) {
    if (!kept.has(node)) {
      node.remove();
    }
  }
  steps.reduceRight((next, step, to) => {
    // The plan holds one step for each child of the response.
    const arrival = /** @type {ChildNode} */ (arriving[to]);
    if (!("keep" in step)) {
      put(element, arrival, next);
      if (step.marked) {
        work.marked.push(/** @type {Element} */ (arrival));
      }
      return arrival;
    }
    const node = /** @type {ChildNode} */ (before[step.keep]);
    if (step.move) {
      move(element, node, next, work);
    }
    if (typeof step.change === "string") {
      /** @type {Text} */ (node).data = step.change;
    } else if (step.change) {
      apply(
        /** @type {Element} */ (node),
        /** @type {Element} */ (arrival),
        step.change,
        work,
      );
    }
    return node;
  }, /** @type {ChildNode | null} */ (null));
}

/**
 * Moves a child of the element before another. moveBefore keeps the state
 * of the child. A browser without it takes the child out and puts it in
 * again: the child loses the focus inside it and the scroll positions of
 * its boxes, which settle gives back, a transition in it stops at its end
 * and an animation in it starts again. In each browser the move collapses a
 * selection in the child: settle gives it back when the child held the
 * whole of it, and the browser keeps only the part outside the child when
 * the child held one end.
 * @param {Element} element
 * @param {ChildNode} node
 * @param {ChildNode | null} next
 * @param {Work} work
 */
function move(element, node, next, work) {
  work.selected ??= selectedIn(element.ownerDocument, node);
  const able =
    /** @type {{moveBefore?: (node: Node, child: Node | null) => void}} */ (
      element
    );
  if (able.moveBefore) {
    able.moveBefore(node, next);
  } else {
    put(element, node, next);
    work.taken.push(node);
  }
}

/**
 * Puts a node among the children of the element, before another child or at
 * the end.
 * @param {Element} element
 * @param {ChildNode} node
 * @param {ChildNode | null} next
 */
function put(element, node, next) {
  if (next) {
    next.before(node);
  } else {
    element.append(node);
  }
}
