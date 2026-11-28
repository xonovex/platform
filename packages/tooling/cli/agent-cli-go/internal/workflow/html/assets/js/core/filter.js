// The rules of the filter of the lists of a page: which records match what
// the reader asks, which groups of records then show, which folded groups
// open, and how the address of the page holds what the reader asks. A record
// matches when its text holds every word that the reader typed, whatever the
// case and the diacritics, and when it has a chosen value of each facet with
// a chosen value. The address holds the words in the parameter find and each
// chosen value in a parameter find-<facet>; the server reads neither.

/**
 * What the reader asks of the lists.
 * @typedef {object} Asked
 * @property {string} words The text of the field, as the reader typed it.
 * @property {ReadonlySet<string>} chosen The chosen values of the facets,
 * each as the trait "<facet>:<value>".
 */

/**
 * One record of a list.
 * @typedef {object} Found
 * @property {string} text The text of the record, folded.
 * @property {ReadonlySet<string>} traits The traits of the record.
 */

/**
 * One group of records of a list.
 * @typedef {object} Group
 * @property {readonly number[]} records The places of its records in the
 * list of every record.
 * @property {boolean} folded Whether the reader opens and closes the group.
 */

/**
 * What the lists show for what the reader asks.
 * @typedef {object} Shown
 * @property {boolean[]} records Whether each record shows.
 * @property {boolean[]} groups Whether each group shows.
 * @property {boolean[]} opened Whether the filter opens each group.
 * @property {number} count The number of records that show.
 */

/** The parameter of the address that holds the words. */
const wordsParameter = "find";

/** The start of the parameter of the address that holds a value of a facet. */
const facetParameter = "find-";

/**
 * A reader who asks nothing.
 * @type {Asked}
 */
export const nothing = {words: "", chosen: new Set()};

/**
 * Whether the reader asks anything of the lists.
 * @param {Asked} asked
 * @returns {boolean}
 */
export function isAsking({words, chosen}) {
  return words.trim() !== "" || chosen.size > 0;
}

/**
 * The text in lower case and without its diacritics.
 * @param {string} text
 * @returns {string}
 */
function folded(text) {
  return text
    .normalize("NFD")
    .replaceAll(/\p{M}+/gu, "")
    .toLowerCase();
}

/**
 * The names that a text holds with spaces between them.
 * @param {string | null | undefined} text
 * @returns {string[]}
 */
function namesOf(text) {
  return (text ?? "").split(/\s+/).filter((name) => name !== "");
}

/**
 * The record with the text and the traits that the page writes for it.
 * @param {string} text
 * @param {string | null | undefined} traits The traits with spaces between
 * them.
 * @returns {Found}
 */
export function recordOf(text, traits) {
  return {text: folded(text), traits: new Set(namesOf(traits))};
}

/**
 * The facet of a trait.
 * @param {string} trait
 * @returns {string}
 */
function facetOf(trait) {
  return trait.slice(0, Math.max(0, trait.indexOf(":")));
}

/**
 * The chosen traits of each facet.
 * @param {ReadonlySet<string>} chosen
 * @returns {string[][]}
 */
function byFacet(chosen) {
  /** @type {Map<string, string[]>} */
  const facets = new Map();
  for (const trait of chosen) {
    facets.set(facetOf(trait), [...(facets.get(facetOf(trait)) ?? []), trait]);
  }
  return [...facets.values()];
}

/**
 * What the lists show for what the reader asks. A reader who asks nothing
 * sees every record and every group as the page has them.
 * @param {Asked} asked
 * @param {readonly Found[]} records
 * @param {readonly Group[]} groups
 * @returns {Shown}
 */
export function found(asked, records, groups) {
  const words = namesOf(folded(asked.words));
  const facets = byFacet(asked.chosen);
  const shown = records.map(
    ({text, traits}) =>
      words.every((word) => text.includes(word)) &&
      facets.every((values) => values.some((trait) => traits.has(trait))),
  );
  const asking = isAsking(asked);
  const parts = groups.map((group) => {
    const some = group.records.some((at) => shown[at]);
    return {shows: some || !asking, opens: some && asking && group.folded};
  });
  return {
    records: shown,
    groups: parts.map(({shows}) => shows),
    opened: parts.map(({opens}) => opens),
    count: shown.filter(Boolean).length,
  };
}

/**
 * The sentence that says how many records show.
 * @param {number} count The number of records that show.
 * @param {number} total The number of records.
 * @param {string} unit What the records are, such as "decisions".
 * @param {boolean} asking Whether the reader asks anything.
 * @returns {string}
 */
export function counted(count, total, unit, asking) {
  return asking
    ? `${String(count)} of ${String(total)} ${unit}`
    : `${String(total)} ${unit}`;
}

/**
 * What the reader asks after the field holds the words.
 * @param {Asked} asked
 * @param {string} words
 * @returns {Asked}
 */
export function worded({chosen}, words) {
  return {words, chosen};
}

/**
 * What the reader asks after a press on the value of a facet: the value is
 * chosen, or no longer chosen.
 * @param {Asked} asked
 * @param {string} trait
 * @returns {Asked}
 */
export function toggled({words, chosen}, trait) {
  const next = new Set(chosen);
  if (!next.delete(trait)) {
    next.add(trait);
  }
  return {words, chosen: next};
}

/**
 * What the reader asks after a link that sets a facet: the value is the one
 * chosen value of its facet.
 * @param {Asked} asked
 * @param {string} trait
 * @returns {Asked}
 */
export function only({words, chosen}, trait) {
  const others = [...chosen].filter(
    (other) => facetOf(other) !== facetOf(trait),
  );
  return {words, chosen: new Set([...others, trait])};
}

/**
 * A part of a query without its percent encoding. A part that is no valid
 * encoding stands for its own text.
 * @param {string} text
 * @returns {string}
 */
function decoded(text) {
  try {
    return decodeURIComponent(text.replaceAll("+", " "));
  } catch {
    return text;
  }
}

/**
 * A text as a part of a query.
 * @param {string} text
 * @returns {string}
 */
function encoded(text) {
  return encodeURIComponent(text).replaceAll("%20", "+");
}

/**
 * The parameters of a query, each with its text in the query.
 * @param {string} search The query with its question mark, or the empty
 * string.
 * @returns {{name: string, value: string, text: string}[]}
 */
function parameters(search) {
  return search
    .replace(/^\?/, "")
    .split("&")
    .filter((text) => text !== "")
    .map((text) => {
      const sign = text.indexOf("=");
      const end = sign === -1 ? text.length : sign;
      return {
        name: decoded(text.slice(0, end)),
        value: decoded(text.slice(end + 1)),
        text,
      };
    });
}

/**
 * Whether the parameter of an address belongs to the filter.
 * @param {string} name
 * @returns {boolean}
 */
function isOwn(name) {
  return name === wordsParameter || name.startsWith(facetParameter);
}

/**
 * The query with the parameters that hold the texts.
 * @param {string[]} texts
 * @returns {string}
 */
function queryOf(texts) {
  return texts.length === 0 ? "" : "?" + texts.join("&");
}

/**
 * What the query of an address asks of the lists.
 * @param {string} search The query with its question mark, or the empty
 * string.
 * @returns {Asked}
 */
export function askedOf(search) {
  let words = "";
  /** @type {Set<string>} */
  const chosen = new Set();
  for (const {name, value} of parameters(search)) {
    if (name === wordsParameter) {
      words = value;
    } else if (value !== "" && name.startsWith(facetParameter)) {
      chosen.add(`${name.slice(facetParameter.length)}:${value}`);
    }
  }
  return {words, chosen};
}

/**
 * The query of the address that holds what the reader asks: every other
 * parameter of the query as it is, then the words and the chosen values.
 * @param {string} search The query of the address now.
 * @param {Asked} asked
 * @returns {string}
 */
export function searchOf(search, {words, chosen}) {
  const texts = parameters(search)
    .filter(({name}) => !isOwn(name))
    .map(({text}) => text);
  if (words.trim() !== "") {
    texts.push(`${wordsParameter}=${encoded(words.trim())}`);
  }
  for (const trait of chosen) {
    const facet = facetOf(trait);
    const value = trait.slice(facet.length + 1);
    texts.push(`${encoded(facetParameter + facet)}=${encoded(value)}`);
  }
  return queryOf(texts);
}

/**
 * The query that the server reads of the query of an address: the query
 * without the parameters of the filter.
 * @param {string} search
 * @returns {string}
 */
export function served(search) {
  return searchOf(search, nothing);
}
