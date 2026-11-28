// Marks the places of the content that a live update changed. A mark stays
// until its place has been in view for a while, then fades. The mark is the
// attribute data-changed, which this behavior owns: "new" until the reader
// has had the place in view, then "seen" while it fades.

import {own, release} from "./owned.js";

/** @import {Shown} from "./update.js" */

const mark = "data-changed";

/** The milliseconds that a place is in view before its mark fades. */
const dwell = 4000;

/** The milliseconds that the stylesheet takes to fade a mark. */
const fade = 1000;

/**
 * Watches for the elements that come into view.
 * @typedef {object} Sight
 * @property {(element: Element) => void} observe
 * @property {(element: Element) => void} unobserve
 */

/**
 * @typedef {object} Clock
 * @property {(delay: number, run: () => void) => void} after Runs once after
 * the delay in milliseconds.
 */

/**
 * @typedef {object} ChangeMarkPorts
 * @property {(listener: (shown: Shown) => void) => void} watch Tells of
 * every update of the page.
 * @property {(seen: (element: Element) => void) => Sight} sight Gives a
 * watch that tells when an element comes into view.
 * @property {Clock} clock
 */

/**
 * @param {ChangeMarkPorts} ports
 */
export function changeMarks({watch, sight, clock}) {
  // The turn of a mark: a place that changes again starts a new one, and
  // the timers of the mark before it then do nothing.
  /** @type {WeakMap<Element, number>} */
  const turns = new WeakMap();
  /**
   * Runs after the delay when the mark of the element is still the one of
   * the turn.
   * @param {Element} element
   * @param {number} turn
   * @param {number} delay
   * @param {() => void} run
   */
  const after = (element, turn, delay, run) => {
    clock.after(delay, () => {
      if (turns.get(element) === turn && element.isConnected) {
        run();
      }
    });
  };
  // The marked places that the reader has not had in view.
  /** @type {Set<Element>} */
  const unseen = new Set();
  const watching = sight((element) => {
    watching.unobserve(element);
    unseen.delete(element);
    const turn = turns.get(element) ?? 0;
    after(element, turn, dwell, () => {
      element.setAttribute(mark, "seen");
      after(element, turn, fade, () => {
        element.removeAttribute(mark);
        release(element, mark);
      });
    });
  });
  watch(({cause, marked}) => {
    // An update can take a marked place out of the page before the reader
    // has had it in view.
    for (const element of unseen) {
      if (!element.isConnected) {
        watching.unobserve(element);
        unseen.delete(element);
      }
    }
    if (cause !== "refresh") {
      return;
    }
    for (const element of marked) {
      turns.set(element, (turns.get(element) ?? 0) + 1);
      own(element, mark);
      element.setAttribute(mark, "new");
      unseen.add(element);
      watching.observe(element);
    }
  });
}
