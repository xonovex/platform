// Writes on an element what a behavior owns of it, so a morph leaves it.

import {owning, ownsAttribute, releasing} from "../core/owned.js";

/**
 * Names an attribute of the element, or its children, as owned by a script.
 * @param {Element} element
 * @param {string} name
 */
export function own(element, name) {
  const value = owning(element.getAttribute(ownsAttribute), name);
  if (element.getAttribute(ownsAttribute) !== value) {
    element.setAttribute(ownsAttribute, value);
  }
}

/**
 * Gives the attribute of the element, or its children, back to the server.
 * @param {Element} element
 * @param {string} name
 */
export function release(element, name) {
  const value = releasing(element.getAttribute(ownsAttribute), name);
  if (value === "") {
    element.removeAttribute(ownsAttribute);
  } else {
    element.setAttribute(ownsAttribute, value);
  }
}
