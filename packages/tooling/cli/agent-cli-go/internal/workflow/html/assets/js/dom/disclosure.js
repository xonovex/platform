// Keeps the open or closed state of each disclosure with an id for the
// browser tab, by the path of the page. The toggle event does not bubble, so
// the behavior listens while the event goes down to its disclosure. A
// disclosure with a choice of the reader is owned by this behavior, so an
// update of the page leaves it; every other one follows the server. Another
// behavior can hold a closed disclosure open for a time, which is no choice
// of the reader: the memory leaves a held disclosure as it is.
// A disclosure that the page marks with data-open-narrow is the main view of
// a narrow window only. The server renders it open for every window, and
// without a choice of the reader this behavior closes it in a wide window.
// The behavior decides that one time, when it first reads the disclosure, so
// the disclosure does not move when the window changes its width.

import {
  choicesKey,
  choicesText,
  chosen,
  isOpen,
  startsOpen,
  storedChoices,
} from "../core/disclosure.js";
import {ownedNames, ownsAttribute} from "../core/owned.js";
import {own, release} from "./owned.js";

const open = "open";

// The attribute of a disclosure that a behavior holds open. Its value says
// whether the hold took the open state from the server, or found it owned.
const held = "data-held-open";
const taken = "taken";

const narrowOnly = "data-open-narrow";

/**
 * Opens a closed disclosure for a time, as no choice of the reader. An
 * update of the page leaves it open.
 * @param {HTMLDetailsElement} details
 */
export function holdOpen(details) {
  if (details.open) {
    return;
  }
  if (!details.hasAttribute(held)) {
    const owned = ownedNames(details.getAttribute(ownsAttribute));
    details.setAttribute(held, owned.includes(open) ? "" : taken);
    own(details, held);
    own(details, open);
  }
  details.open = true;
}

/**
 * Closes a disclosure that a behavior held open, so it is as it was.
 * @param {HTMLDetailsElement} details
 */
export function letGo(details) {
  const hold = details.getAttribute(held);
  if (hold === null) {
    return;
  }
  details.open = false;
  details.removeAttribute(held);
  release(details, held);
  if (hold === taken) {
    release(details, open);
  }
}

/**
 * The storage of the browser tab.
 * @typedef {object} Store
 * @property {(key: string) => string | null} read
 * @property {(key: string, value: string) => void} write
 */

/**
 * @typedef {object} DisclosurePorts
 * @property {ParentNode} root The page.
 * @property {Store} store
 * @property {string} path The path of the page.
 * @property {(listener: () => void) => void} watch Tells of every update of
 * the page.
 * @property {() => boolean} narrow Whether the window is as narrow as the
 * styles need to show a disclosure for a narrow window as the main view.
 */

/**
 * @param {DisclosurePorts} ports
 */
export function disclosureMemory({root, store, path, watch, narrow}) {
  const key = choicesKey(path);
  let choices = storedChoices(store.read(key));
  // The state of each disclosure without a choice of the reader.
  /** @type {Map<string, boolean>} */
  const rendered = new Map();
  // Reads what the server rendered and applies the choices of the reader:
  // when the page loads, and again when an update brought disclosures in.
  const read = () => {
    for (const details of disclosures(root)) {
      if (details.hasAttribute(held)) {
        continue;
      }
      const choice = choices.get(details.id);
      if (choice !== undefined) {
        own(details, open);
        details.open = choice;
      } else if (details.hasAttribute(narrowOnly)) {
        const starts =
          rendered.get(details.id) ?? startsOpen(details.open, true, narrow());
        rendered.set(details.id, starts);
        own(details, open);
        details.open = starts;
      } else {
        rendered.set(details.id, details.open);
      }
    }
  };
  read();
  watch(read);
  // A toggle that leaves the disclosure as the choices have it is no choice
  // of the reader: the browser also sends one for a disclosure that the
  // server rendered open and for one that this behavior restored.
  root.addEventListener(
    "toggle",
    (event) => {
      const details = /** @type {HTMLDetailsElement} */ (event.target);
      if (!details.matches("details[id]") || details.hasAttribute(held)) {
        return;
      }
      const server = rendered.get(details.id) ?? false;
      if (details.open === isOpen(choices, details.id, server)) {
        return;
      }
      choices = chosen(choices, details.id, details.open);
      own(details, open);
      store.write(key, choicesText(choices));
    },
    true,
  );
}

/**
 * @param {ParentNode} root
 * @returns {NodeListOf<HTMLDetailsElement>}
 */
function disclosures(root) {
  return root.querySelectorAll("details[id]");
}
