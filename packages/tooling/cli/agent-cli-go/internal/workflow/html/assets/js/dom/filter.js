// Finds records in the lists of a page. The page marks the place of the
// filter with data-filter; the filter finds the records in what follows that
// place in its parent. A record is an element with data-filter-row, whose
// value holds its traits, and a group of records is an element with
// data-filter-group. The behavior shows the form of the filter, hides the
// records that do not match and the groups that hold none, holds a folded
// group with a match open, says how many records show in the output of the
// form, and keeps what the reader asks in the query of the address at each
// change, so a reload, the way back and a copied link show the same records.
// It tells which records and groups it hides, for a behavior that leads to
// them.
// The button with data-filter-more folds and unfolds the facets, which the
// styles show only in a narrow window. A link with data-filter-set sets one
// facet. Without this behavior the lists are whole and such a link leads to
// the place of the filter.

import {
  askedOf,
  counted,
  found,
  isAsking,
  nothing,
  only,
  recordOf,
  searchOf,
  toggled,
  worded,
} from "../core/filter.js";
import {follows} from "../core/update.js";
import {holdOpen, letGo} from "./disclosure.js";
import {own, release} from "./owned.js";

/** @import {Asked} from "../core/filter.js" */
/** @import {Shown} from "./update.js" */

const hidden = "hidden";
const pressed = "aria-pressed";
const expanded = "aria-expanded";

/**
 * The milliseconds without a key before the page says how many records show,
 * so a screen reader does not say the count of each letter.
 */
const pause = 400;

/**
 * @typedef {object} FilterPorts
 * @property {Document} root
 * @property {object} address The query of the address of the page.
 * @property {() => string} address.read
 * @property {(search: string) => void} address.write Puts the query in the
 * address in place of the one it has.
 * @property {EventTarget} lifecycle Tells when the reader goes through the
 * history.
 * @property {object} clock
 * @property {(delay: number, run: () => void) => void} clock.after
 * @property {(listener: (shown: Shown) => void) => void} watch Tells of
 * every update of the page.
 * @property {(parts: readonly Element[]) => void} hides Takes the records
 * and the groups that the filter hides, each time the lists show what the
 * reader asks.
 */

/**
 * @param {FilterPorts} ports
 */
export function listFilter({root, address, lifecycle, clock, watch, hides}) {
  let asked = nothing;
  // A narrow window folds the facets behind their button.
  let unfolded = false;
  // Each time the lists show what the reader asks counts one turn; a count
  // that waited through a later turn is not said.
  let turn = 0;

  /**
   * Takes what the address or a link asks. The facets unfold for a chosen
   * value, so the reader sees why records are not in the lists.
   * @param {Asked} next
   */
  const take = (next) => {
    asked = next;
    unfolded ||= next.chosen.size > 0;
  };
  /**
   * Shows what the reader asks in the lists, in the controls and in the
   * address, and says how many records show: now, or after the pause while
   * the reader types.
   * @param {boolean} typing
   */
  const show = (typing) => {
    const [place] = all(root, "[data-filter]");
    if (!place) {
      return;
    }
    const {rows, groups} = listsOf(place);
    const shown = found(
      asked,
      rows.map((row) => recordOf(textOf(row), row.dataset.filterRow)),
      groups.map((group) => ({
        records: rows.flatMap((row, at) => (group.contains(row) ? [at] : [])),
        folded: isDisclosure(group),
      })),
    );
    for (const [at, row] of rows.entries()) {
      (shown.records[at] ? unhide : hide)(row);
    }
    for (const [at, group] of groups.entries()) {
      (shown.groups[at] ? unhide : hide)(group);
      if (isDisclosure(group) && shown.opened[at]) {
        holdOpen(group);
      } else if (isDisclosure(group)) {
        letGo(group);
      }
    }
    hides([
      ...rows.filter((_, at) => !shown.records[at]),
      ...groups.filter((_, at) => !shown.groups[at]),
    ]);
    const asking = isAsking(asked);
    for (const form of all(place, "[data-filter-form]")) {
      form.hidden = false;
    }
    for (const field of fieldsOf(place)) {
      if (field.value !== asked.words) {
        field.value = asked.words;
      }
    }
    for (const button of all(place, "[data-filter-value]")) {
      const chosen = asked.chosen.has(button.dataset.filterValue ?? "");
      button.setAttribute(pressed, String(chosen));
    }
    for (const more of all(place, "[data-filter-more]")) {
      more.setAttribute(expanded, String(unfolded));
    }
    for (const empty of all(place, "[data-filter-empty]")) {
      empty.hidden = !asking || shown.count > 0;
    }
    const unit = place.dataset.filterUnit ?? "";
    const sentence = counted(shown.count, rows.length, unit, asking);
    const search = searchOf(address.read(), asked);
    if (search !== address.read()) {
      address.write(search);
    }
    const mine = ++turn;
    const say = () => {
      for (const result of all(place, "[data-filter-result]")) {
        if (mine === turn && result.textContent !== sentence) {
          result.textContent = sentence;
        }
      }
    };
    if (typing) {
      clock.after(pause, say);
    } else {
      say();
    }
  };

  take(askedOf(address.read()));
  show(false);
  // An update that the server published brings records in, and the reader
  // asks the same of them. Every other update shows another view, and the
  // address says what the reader asks of it.
  watch(({cause}) => {
    if (cause !== "refresh") {
      take(askedOf(address.read()));
    }
    show(false);
  });
  lifecycle.addEventListener("popstate", () => {
    take(askedOf(address.read()));
    show(false);
  });
  root.addEventListener("input", (event) => {
    const field = within(event, "[data-filter-words]");
    if (field) {
      asked = worded(asked, /** @type {HTMLInputElement} */ (field).value);
      show(true);
    }
  });
  // Escape empties the field. An empty field leaves the key to the page.
  root.addEventListener("keydown", (event) => {
    const field = within(event, "[data-filter-words]");
    const {key} = /** @type {KeyboardEvent} */ (event);
    if (field && key === "Escape" && asked.words !== "") {
      event.preventDefault();
      asked = worded(asked, "");
      show(false);
    }
  });
  root.addEventListener("click", (event) => {
    const click = /** @type {MouseEvent} */ (event);
    const value = within(click, "[data-filter-value]");
    const more = within(click, "[data-filter-more]");
    const clear = within(click, "[data-filter-clear]");
    const link = within(click, "a[data-filter-set]");
    if (value) {
      asked = toggled(asked, value.dataset.filterValue ?? "");
      show(false);
    } else if (more) {
      unfolded = !unfolded;
      show(false);
    } else if (clear) {
      asked = nothing;
      show(false);
      // The button is in the sentence that the page now hides.
      for (const field of fieldsOf(root)) {
        field.focus();
      }
    } else if (link && plain(click)) {
      // The link leads to the place of the filter. The filter takes the
      // facet after the browser followed the link, so the address of the
      // place holds it and the way back leads to the lists as they were.
      const trait = link.dataset.filterSet ?? "";
      clock.after(0, () => {
        take(only(asked, trait));
        show(false);
      });
    }
  });
}

/**
 * The elements of the page below the root that the selector names.
 * @param {ParentNode} root
 * @param {string} selector
 * @returns {HTMLElement[]}
 */
function all(root, selector) {
  return [
    .../** @type {NodeListOf<HTMLElement>} */ (root.querySelectorAll(selector)),
  ];
}

/**
 * The records and the groups of records that follow the place of the filter
 * in its parent.
 * @param {Element} place
 * @returns {{rows: HTMLElement[], groups: HTMLElement[]}}
 */
function listsOf(place) {
  /** @type {HTMLElement[]} */
  const rows = [];
  /** @type {HTMLElement[]} */
  const groups = [];
  for (
    let part = place.nextElementSibling;
    part;
    part = part.nextElementSibling
  ) {
    if (part.matches("[data-filter-group]")) {
      groups.push(/** @type {HTMLElement} */ (part));
    }
    groups.push(...all(part, "[data-filter-group]"));
    rows.push(...all(part, "[data-filter-row]"));
  }
  return {rows, groups};
}

/**
 * The text of a record that a reader can read or hear: the text of a
 * drawing, and of what the page hides from assistive technology, is not
 * part of it.
 * @param {Node} node
 * @returns {string}
 */
function textOf(node) {
  if (node.nodeType === node.TEXT_NODE) {
    return node.nodeValue ?? "";
  }
  if (
    node.nodeType !== node.ELEMENT_NODE ||
    /** @type {Element} */ (node).matches("svg, [aria-hidden='true']")
  ) {
    return "";
  }
  return Array.from(node.childNodes, textOf).join("");
}

/**
 * Hides the element. An update of the page leaves it hidden.
 * @param {HTMLElement} element
 */
function hide(element) {
  own(element, hidden);
  element.hidden = true;
}

/**
 * Shows an element that this behavior hid.
 * @param {HTMLElement} element
 */
function unhide(element) {
  if (element.hidden) {
    element.hidden = false;
    release(element, hidden);
  }
}

/**
 * @param {Element} group
 * @returns {group is HTMLDetailsElement}
 */
function isDisclosure(group) {
  return group.matches("details");
}

/**
 * The fields for the words of the filter.
 * @param {ParentNode} root
 * @returns {HTMLInputElement[]}
 */
function fieldsOf(root) {
  return /** @type {HTMLInputElement[]} */ (all(root, "[data-filter-words]"));
}

/**
 * The element around the target of the event that the selector names.
 * @param {Event} event
 * @param {string} selector
 * @returns {HTMLElement | null}
 */
function within(event, selector) {
  const at = /** @type {Partial<Element> | null} */ (event.target);
  return /** @type {HTMLElement | null} */ (at?.closest?.(selector) ?? null);
}

/**
 * Whether the click follows its link in this browser tab.
 * @param {MouseEvent} click
 * @returns {boolean}
 */
function plain(click) {
  return follows({
    prevented: click.defaultPrevented,
    button: click.button,
    modified: click.metaKey || click.ctrlKey || click.shiftKey || click.altKey,
  });
}
