// Which part of a page the reader has in view, from the places of the parts
// that the outline of the page links to. A link to a part puts the top edge
// of the part on a line below the header. The reader has reached a part
// when its top edge is on that line or above it, and reads the part that
// was reached last. At the end of a page the last parts cannot reach the
// line, so the reader has in view the part that the address names, when
// the window shows it, and else the last part of the window. A part in a
// column beside the text is in view with the text and is reached by no
// scroll of it, so the reader never has it in view in place of the text.

/**
 * The place of a part of the page.
 * @typedef {object} Place
 * @property {string} id The id of the part.
 * @property {number} top The distance in CSS pixels from the top edge of
 * the window down to the top edge of the part.
 * @property {number} line The distance from the top edge of the window down
 * to the line where a link puts the top edge of the part.
 * @property {boolean} [beside] Whether the part stands in a column beside
 * the text of the page.
 */

/**
 * How far the reader has scrolled the page.
 * @typedef {object} Scroll
 * @property {number} height The height of the window in CSS pixels.
 * @property {number} above The distance that the page is scrolled from its
 * start.
 * @property {number} below The distance that the page can scroll to its
 * end.
 */

/** The pixels that the browser may round a place away from its line. */
const rounding = 1;

/**
 * The id of the part that the reader has in view, or null above the first
 * part.
 * @param {readonly Place[]} places
 * @param {Scroll} scroll
 * @param {string} aimed The id that the address of the page names, or the
 * empty string.
 * @returns {string | null}
 */
export function partInView(places, scroll, aimed) {
  const text = places.filter((place) => !place.beside);
  const atEnd = scroll.below <= rounding;
  if (
    atEnd &&
    text.some(
      (place) =>
        place.id === aimed && place.top >= 0 && place.top < scroll.height,
    )
  ) {
    return aimed;
  }
  const last = atEnd && scroll.above > 0;
  const candidates = text.filter((place) =>
    last ? place.top < scroll.height : place.top <= place.line + rounding,
  );
  /** @type {Place | null} */
  let current = null;
  for (const place of candidates) {
    if (current === null || place.top >= current.top) {
      current = place;
    }
  }
  return current === null ? null : current.id;
}

/**
 * The id of the part that the fragment of an address names, or the empty
 * string for an address without one. A fragment that is not a valid encoding
 * names the part with exactly its text.
 * @param {string} hash The fragment with its number sign.
 * @returns {string}
 */
export function partNamed(hash) {
  const id = hash.slice(1);
  try {
    return decodeURIComponent(id);
  } catch {
    return id;
  }
}
