// What the scripts own of an element. The page or a behavior names it in one
// attribute of the element, and a morph then leaves it as the page has it:
// the server does not know what a reader opened, what a behavior hid or what
// a behavior wrote.

/**
 * The attribute that names what the scripts own of its element: the names of
 * attributes, with spaces between them, and ownedChildren.
 */
export const ownsAttribute = "data-script-owns";

/** The name that stands for the child nodes of the element. */
export const ownedChildren = "children";

/**
 * The names that the value of the attribute holds.
 * @param {string | null | undefined} value
 * @returns {string[]}
 */
export function ownedNames(value) {
  return (value ?? "").split(/\s+/).filter((name) => name !== "");
}

/**
 * The value of the attribute with the name in it.
 * @param {string | null | undefined} value
 * @param {string} name
 * @returns {string}
 */
export function owning(value, name) {
  const names = ownedNames(value);
  return (names.includes(name) ? names : [...names, name]).join(" ");
}

/**
 * The value of the attribute without the name, empty when no name is left.
 * @param {string | null | undefined} value
 * @param {string} name
 * @returns {string}
 */
export function releasing(value, name) {
  return ownedNames(value)
    .filter((owned) => owned !== name)
    .join(" ");
}
