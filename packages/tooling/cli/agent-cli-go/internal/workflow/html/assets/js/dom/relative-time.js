// Keeps the age of each instant of the page correct and gives each instant
// the time on the clock of the reader. The page marks an instant whose text
// is its age with data-time="age", and one whose text is a clock time with
// data-time="clock".

import {ageWords, clockIn, phrase} from "../core/relative-time.js";

/** @import {Age} from "../core/relative-time.js" */

/**
 * @typedef {object} Clock
 * @property {() => number} now The instant now, in milliseconds.
 * @property {(delay: number, run: () => void) => void} after Runs once after
 * the delay in milliseconds.
 */

/**
 * @typedef {object} TimePorts
 * @property {ParentNode} root The page.
 * @property {Clock} clock
 * @property {string} timeZone The time zone of the reader.
 * @property {(listener: () => void) => void} watch Tells of every update of
 * the page.
 */

/**
 * @param {TimePorts} ports
 */
export function relativeTimes({root, clock, timeZone, watch}) {
  const ageOf = ageWords();
  const local = clockIn(timeZone);
  // An update of the page starts a new turn, and the timer of the turn
  // before it then does nothing.
  let turn = 0;
  const update = () => {
    turn += 1;
    const mine = turn;
    const now = clock.now();
    let wait = Number.POSITIVE_INFINITY;
    for (const time of instants(root)) {
      const instant = Date.parse(time.dateTime);
      if (Number.isNaN(instant)) {
        continue;
      }
      const age = ageOf(now - instant);
      wait = Math.min(wait, age.lasts);
      show(time, age, local(instant));
    }
    if (Number.isFinite(wait)) {
      clock.after(wait, () => {
        if (mine === turn) {
          update();
        }
      });
    }
  };
  update();
  watch(update);
}

/**
 * Writes the age and the local time of one instant.
 * @param {HTMLTimeElement} time
 * @param {Age} age
 * @param {string} local
 */
function show(time, age, local) {
  if (time.dataset.time !== "age") {
    name(time, `${local} (${phrase(age)})`);
    return;
  }
  name(time, local);
  const count = time.querySelector("[data-time-count]");
  const unit = time.querySelector("[data-time-unit]");
  if (count && unit) {
    write(count, age.count);
    write(unit, age.unit);
  } else {
    write(time, phrase(age));
  }
}

/**
 * Sets the title when it differs, so an instant that stays the same changes
 * nothing in the page.
 * @param {HTMLElement} node
 * @param {string} title
 */
function name(node, title) {
  if (node.title !== title) {
    node.title = title;
  }
}

/**
 * Sets the text when it differs.
 * @param {Element} node
 * @param {string} text
 */
function write(node, text) {
  if (node.textContent !== text) {
    node.textContent = text;
  }
}

/**
 * @param {ParentNode} root
 * @returns {NodeListOf<HTMLTimeElement>}
 */
function instants(root) {
  return root.querySelectorAll("time[data-time]");
}
