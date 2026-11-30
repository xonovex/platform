// The rules of an update of the page in place: which answer of the server
// the page can show, and which click asks for one. Every other answer and
// every other click go the way of the browser, a full load.

/**
 * What the server answered to the request for a page.
 * @typedef {object} Answer
 * @property {boolean} ok Whether the status says that the request succeeded.
 * @property {string} type The media type of the answer.
 * @property {string} asked The path that the page asked for.
 * @property {string} given The path that answered, after every redirect.
 */

/**
 * Whether the answer is the page that the script asked for.
 * @param {Answer} answer
 * @returns {boolean}
 */
export function answers({ok, type, asked, given}) {
  return ok && /^text\/html\b/i.test(type) && asked === given;
}

/**
 * Whether the answer is a page of the same build as the page that shows: the
 * names of the stylesheets and scripts hold the digest of the build, and a
 * page can only become a page with the same styles and behaviors.
 * @param {ReadonlyArray<string>} page The assets that the page loads.
 * @param {ReadonlyArray<string>} answer The assets that the answer loads.
 * @returns {boolean}
 */
export function sameBuild(page, answer) {
  return (
    page.length > 0 &&
    page.length === answer.length &&
    page.every((asset, at) => asset === answer[at])
  );
}

/**
 * A click on a link.
 * @typedef {object} Click
 * @property {boolean} prevented Whether another listener took the click.
 * @property {number} button
 * @property {boolean} modified Whether the reader held a modifier key.
 */

/**
 * Whether the click asks for the link in this browser tab: the main button
 * with no modifier key, which the browser reads as another tab or a
 * download.
 * @param {Click} click
 * @returns {boolean}
 */
export function follows({prevented, button, modified}) {
  return !prevented && button === 0 && !modified;
}

/**
 * A box in the window, by the distances in CSS pixels from the top and the
 * left edge of the window to its edges.
 * @typedef {object} Edges
 * @property {number} top
 * @property {number} bottom
 * @property {number} left
 * @property {number} right
 */

/**
 * Whether the reader lacks a part of the box that the room of the window can
 * show: no part of the box is in the room, or the room cuts a box that it
 * can hold whole. A box that is larger than the room is in view while a part
 * of it shows.
 * @param {Edges} box
 * @param {Edges} room The window below its sticky header.
 * @returns {boolean}
 */
export function outOfView(box, room) {
  const away =
    box.bottom <= room.top ||
    box.top >= room.bottom ||
    box.right <= room.left ||
    box.left >= room.right;
  const cut =
    box.top < room.top ||
    box.bottom > room.bottom ||
    box.left < room.left ||
    box.right > room.right;
  const fits =
    box.bottom - box.top <= room.bottom - room.top &&
    box.right - box.left <= room.right - room.left;
  return away || (cut && fits);
}
