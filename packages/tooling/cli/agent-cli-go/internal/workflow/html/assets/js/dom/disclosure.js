// Keeps the open or closed state of each disclosure with an id for the
// browser tab, by the path of the page. The toggle event does not bubble, so
// the behavior listens while the event goes down to its disclosure. A
// disclosure with a choice of the reader is owned by this behavior, so an
// update of the page leaves it; every other one follows the server.

import {
  choicesKey,
  choicesText,
  chosen,
  isOpen,
  storedChoices,
} from "../core/disclosure.js";
import {own} from "./owned.js";

const open = "open";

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
 */

/**
 * @param {DisclosurePorts} ports
 */
export function disclosureMemory({root, store, path, watch}) {
  const key = choicesKey(path);
  let choices = storedChoices(store.read(key));
  /** @type {Map<string, boolean>} */
  const rendered = new Map();
  // Reads what the server rendered and applies the choices of the reader:
  // when the page loads, and again when an update brought disclosures in.
  const read = () => {
    for (const details of disclosures(root)) {
      const choice = choices.get(details.id);
      if (choice === undefined) {
        rendered.set(details.id, details.open);
      } else {
        own(details, open);
        details.open = choice;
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
      if (!details.matches("details[id]")) {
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
