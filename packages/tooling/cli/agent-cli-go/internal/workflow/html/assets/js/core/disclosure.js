// The memory of the disclosures of one page: which ones the reader opened or
// closed in this browser tab. A disclosure without a choice keeps the state
// that the server gave it, so one that the server opens because it needs the
// reader stays open until the reader closes it.

/**
 * The choice of the reader for each disclosure by its id: open or closed.
 * @typedef {ReadonlyMap<string, boolean>} Choices
 */

/**
 * The key of the choices of the page at the path in the storage of the
 * browser tab.
 * @param {string} path
 * @returns {string}
 */
export function choicesKey(path) {
  return "agent-cli-workflow-disclosures:" + path;
}

/**
 * The choices that the storage holds. A text that is no record of choices
 * holds none.
 * @param {string | null} stored
 * @returns {Choices}
 */
export function storedChoices(stored) {
  /** @type {Map<string, boolean>} */
  const choices = new Map();
  for (const [id, open] of entries(stored)) {
    if (typeof open === "boolean") {
      choices.set(id, open);
    }
  }
  return choices;
}

/**
 * @param {string | null} stored
 * @returns {[string, unknown][]}
 */
function entries(stored) {
  try {
    /** @type {unknown} */
    const record = JSON.parse(stored ?? "");
    return typeof record === "object" &&
      record !== null &&
      !Array.isArray(record)
      ? Object.entries(record)
      : [];
  } catch {
    return [];
  }
}

/**
 * The choices as the storage keeps them.
 * @param {Choices} choices
 * @returns {string}
 */
export function choicesText(choices) {
  return JSON.stringify(Object.fromEntries(choices));
}

/**
 * The choices after the reader opened or closed the disclosure.
 * @param {Choices} choices
 * @param {string} id
 * @param {boolean} open
 * @returns {Choices}
 */
export function chosen(choices, id, open) {
  return new Map([...choices, [id, open]]);
}

/**
 * Whether a disclosure starts open, before a choice of the reader. The
 * server opens a disclosure that is the main view of a narrow window for
 * every window, because it does not know the window: in a wide window such
 * a disclosure starts closed.
 * @param {boolean} rendered Whether the server rendered it open.
 * @param {boolean} narrowOnly Whether it is open for a narrow window only.
 * @param {boolean} narrow Whether the window is narrow.
 * @returns {boolean}
 */
export function startsOpen(rendered, narrowOnly, narrow) {
  return rendered && (narrow || !narrowOnly);
}

/**
 * Whether the disclosure is open: by the choice of the reader, or else as
 * the server rendered it.
 * @param {Choices} choices
 * @param {string} id
 * @param {boolean} rendered
 * @returns {boolean}
 */
export function isOpen(choices, id, rendered) {
  return choices.get(id) ?? rendered;
}
