// The neighbors of a box of a drawing: the lines that start or end at the
// box, and the boxes at the other ends of those lines.

/**
 * One line of a drawing.
 * @typedef {object} Link
 * @property {string} from The id of the box where the line starts.
 * @property {string} to The id of the box where the line ends.
 */

/**
 * What stands out with a box.
 * @typedef {object} Near
 * @property {number[]} lines The places of the lines of the box in the list
 * of every line.
 * @property {ReadonlySet<string>} boxes The ids of the boxes at the other
 * ends of those lines.
 */

/**
 * The lines of the box with the id and the boxes at their other ends.
 * @param {readonly Link[]} links
 * @param {string} id
 * @returns {Near}
 */
export function neighborsOf(links, id) {
  /** @type {number[]} */
  const lines = [];
  /** @type {Set<string>} */
  const boxes = new Set();
  for (const [at, {from, to}] of links.entries()) {
    if (from === id || to === id) {
      lines.push(at);
      boxes.add(from === id ? to : from);
    }
  }
  boxes.delete(id);
  return {lines, boxes};
}
