// The plan of a morph: what makes the tree of the page the tree of a response
// of the server while the nodes of the page stay. A node of the page is the
// same node as a node of the response when both have the same id, or else
// when both are equal, or else when both are the next node of their kind
// without an id. The plan leaves what the scripts own of an element, names
// the places of the content that changed, and collects what the page
// announces. Both trees are plain descriptions, so the plan names a child by
// its place among the children that the description holds.

import {ownedChildren, ownedNames, ownsAttribute} from "./owned.js";

/**
 * The attribute whose value the page announces when a morph brings its
 * element in or changes the value.
 */
export const announceAttribute = "data-announce";

/** The element that holds the content of the page. */
const content = "MAIN";

/**
 * The elements of the content that are a place of it, a row or a panel: a
 * change inside one is a change of the nearest one around it.
 */
const places = new Set([
  "TR",
  "LI",
  "P",
  "DT",
  "DD",
  "H1",
  "H2",
  "H3",
  "H4",
  "H5",
  "H6",
  "PRE",
  "BLOCKQUOTE",
  "SUMMARY",
  "TABLE",
  "UL",
  "OL",
  "DL",
  "FIGURE",
  "DETAILS",
  "SECTION",
  "ARTICLE",
]);

const prime = 16_777_619;
const textSeed = 1;
const elementSeed = 2;
const attributeSeed = 3;

/**
 * An element. The name is the name that its document gives it, so an element
 * of HTML and an element of SVG with one name are two kinds.
 * @typedef {object} ElementShape
 * @property {string} name
 * @property {ReadonlyArray<readonly [name: string, value: string]>} attributes
 * @property {ReadonlyArray<Shape>} children
 */

/**
 * A text node.
 * @typedef {object} TextShape
 * @property {string} text
 */

/** @typedef {ElementShape | TextShape} Shape */

/**
 * What makes an element of the page the element of the response: the
 * attributes to set, or to remove when the value is null, and the steps that
 * give its children, or null when the children stay as they are. A marked
 * element is a place of the content that changed.
 * @typedef {object} Patch
 * @property {ReadonlyArray<readonly [name: string, value: string | null]>} attributes
 * @property {ReadonlyArray<Step> | null} children
 * @property {boolean} marked
 */

/**
 * A child that the page keeps: its place among the children of the page,
 * whether it moves, and its change: the patch of an element, the text of a
 * text node, or null.
 * @typedef {object} Kept
 * @property {number} keep
 * @property {boolean} move
 * @property {Patch | string | null} change
 */

/**
 * A child that the page takes from the response.
 * @typedef {object} Taken
 * @property {boolean} marked
 */

/**
 * The child of the response at the place of the step.
 * @typedef {Kept | Taken} Step
 */

/**
 * @typedef {object} Plan
 * @property {Patch | null} patch The patch of the root, null when the page
 * is the response already.
 * @property {number} rows The number of places of the content that changed.
 * @property {string[]} notes What the page announces.
 */

/**
 * What the server said of an element: without what the scripts own of it.
 * @typedef {object} Facts
 * @property {number} hash
 * @property {ReadonlyArray<readonly [name: string, value: string]>} attributes
 * @property {ReadonlyArray<Shape>} children
 * @property {ReadonlySet<string>} owned
 */

/**
 * Where an element stands: outside the content, at the top of it, or inside
 * an element of it.
 * @typedef {"outside" | "top" | "inside"} Place
 */

/**
 * @typedef {object} Context
 * @property {Map<ElementShape, Facts>} index
 * @property {string[]} notes
 * @property {number} rows
 */

/**
 * @typedef {object} Old A child of the page.
 * @property {number} at
 * @property {Shape} node
 * @property {string} id
 */

/**
 * @typedef {object} Match A child of the response and the same node of the page.
 * @property {Shape} node
 * @property {string} id
 * @property {Old | null} old
 */

/**
 * A row of kept children in rising order that ends at the child at a place,
 * with the row before that child.
 * @typedef {object} Run
 * @property {number} at
 * @property {number} weight
 * @property {Run | null} before
 */

/**
 * Plans the morph of the page into the response. Both roots are elements of
 * one name.
 * @param {ElementShape} page
 * @param {ElementShape} response
 * @returns {Plan}
 */
export function plan(page, response) {
  /** @type {Context} */
  const context = {index: new Map(), notes: [], rows: 0};
  read(page, context.index);
  read(response, context.index);
  const {patch} = patchOf(page, response, "outside", context);
  return {
    patch,
    rows: context.rows,
    notes: [...new Set(context.notes.filter((note) => note !== ""))],
  };
}

/**
 * Reads the facts of every element below the node into the index and returns
 * the hash of the node.
 * @param {Shape} node
 * @param {Map<ElementShape, Facts>} index
 * @returns {number}
 */
function read(node, index) {
  if ("text" in node) {
    return mix(textSeed, node.text);
  }
  const owned = new Set(ownedNames(valueOf(node, ownsAttribute)));
  const attributes = node.attributes.filter(
    ([name]) => name !== ownsAttribute && !owned.has(name),
  );
  const children = owned.has(ownedChildren) ? [] : node.children;
  // The sum does not depend on the order of the attributes, which differs
  // between an element that a morph changed and the element of the server.
  const own = attributes.reduce(
    (sum, [name, value]) => sum + mix(mix(attributeSeed, name), "=" + value),
    mix(elementSeed, node.name),
  );
  const hash = children.reduce(
    (mixed, child) => Math.imul(mixed ^ read(child, index), prime),
    Math.trunc(own),
  );
  index.set(node, {hash, attributes, children, owned});
  return hash;
}

/**
 * @param {number} hash
 * @param {string} text
 * @returns {number}
 */
function mix(hash, text) {
  let mixed = hash;
  for (const character of text) {
    mixed = Math.imul(mixed ^ Number(character.codePointAt(0)), prime);
  }
  return mixed;
}

/**
 * @param {ElementShape} element
 * @param {Map<ElementShape, Facts>} index
 * @returns {Facts}
 */
function factsOf(element, index) {
  // read holds every element of both trees.
  return /** @type {Facts} */ (index.get(element));
}

/**
 * @param {ElementShape} element
 * @param {string} name
 * @returns {string | undefined}
 */
function valueOf(element, name) {
  return element.attributes.find(([held]) => held === name)?.[1];
}

/**
 * The kind of a node: the name of an element, or one name for every text.
 * @param {Shape} node
 * @returns {string}
 */
function kindOf(node) {
  return "text" in node ? "#text" : node.name;
}

/**
 * What names a node among its siblings: its kind and its id, empty for a
 * node without an id.
 * @param {Shape} node
 * @returns {string}
 */
function identity(node) {
  const id = "text" in node ? undefined : valueOf(node, "id");
  return id ? kindOf(node) + "#" + id : "";
}

/**
 * The key of the nodes that can be equal to the node.
 * @param {Shape} node
 * @param {Map<ElementShape, Facts>} index
 * @returns {string}
 */
function likeness(node, index) {
  const hash =
    "text" in node ? mix(textSeed, node.text) : factsOf(node, index).hash;
  return kindOf(node) + " " + String(hash);
}

/**
 * Whether two nodes of one kind are equal in what the server said of them.
 * @param {Shape} a
 * @param {Shape} b
 * @param {Map<ElementShape, Facts>} index
 * @returns {boolean}
 */
function equal(a, b, index) {
  if ("text" in a) {
    return a.text === /** @type {TextShape} */ (b).text;
  }
  const x = factsOf(a, index);
  const y = factsOf(/** @type {ElementShape} */ (b), index);
  return (
    x.hash === y.hash &&
    x.attributes.length === y.attributes.length &&
    x.attributes.every(([name, value]) =>
      y.attributes.some(([other, held]) => other === name && held === value),
    ) &&
    x.children.length === y.children.length &&
    x.children.every((child, at) => {
      const other = /** @type {Shape} */ (y.children[at]);
      return kindOf(child) === kindOf(other) && equal(child, other, index);
    })
  );
}

/**
 * The patch of an element of the page, and whether it holds a change that no
 * place of the content below it has taken.
 * @param {ElementShape} before
 * @param {ElementShape} after
 * @param {Place} place
 * @param {Context} context
 * @returns {{patch: Patch | null, loose: boolean}}
 */
function patchOf(before, after, place, context) {
  if (equal(before, after, context.index)) {
    return {patch: null, loose: false};
  }
  const {owned} = factsOf(before, context.index);
  const attributes = attributeChanges(before, after, owned);
  if (attributes.some(([name]) => name === announceAttribute)) {
    context.notes.push(valueOf(after, announceAttribute) ?? "");
  }
  const within = owned.has(ownedChildren)
    ? {steps: null, loose: false}
    : stepsOf(before.children, after.children, below(after, place), context);
  const loose = attributes.length > 0 || within.loose;
  const marked = loose && takes(after, place);
  context.rows += Number(marked);
  const idle = attributes.length === 0 && within.steps === null;
  return {
    patch: idle ? null : {attributes, children: within.steps, marked},
    loose: loose && !marked,
  };
}

/**
 * The attributes that the response sets and removes, without the ones that
 * the scripts own.
 * @param {ElementShape} before
 * @param {ElementShape} after
 * @param {ReadonlySet<string>} owned
 * @returns {(readonly [string, string | null])[]}
 */
function attributeChanges(before, after, owned) {
  /** @param {string} name */
  const follows = (name) => name !== ownsAttribute && !owned.has(name);
  const set = after.attributes.filter(
    ([name, value]) => follows(name) && valueOf(before, name) !== value,
  );
  const removed = before.attributes
    .filter(([name]) => follows(name) && valueOf(after, name) === undefined)
    .map(([name]) => /** @type {const} */ ([name, null]));
  return [...set, ...removed];
}

/**
 * Where the children of the element stand.
 * @param {ElementShape} element
 * @param {Place} place
 * @returns {Place}
 */
function below(element, place) {
  if (element.name === content) {
    return "top";
  }
  return place === "outside" ? "outside" : "inside";
}

/**
 * Whether the element is the place of a change in or below it: a row or a
 * panel of the content, or else the element at the top of the content.
 * @param {ElementShape} element
 * @param {Place} place
 * @returns {boolean}
 */
function takes(element, place) {
  return place === "top" || (place === "inside" && places.has(element.name));
}

/**
 * Whether the reader can see that the node came, went or changed: an
 * element, or a text with more than white space.
 * @param {Shape} node
 * @returns {boolean}
 */
function shows(node) {
  return !("text" in node) || node.text.trim() !== "";
}

/**
 * The steps that give the children of the response from the children of the
 * page, null when the children are the same already, and whether they hold a
 * change that no place of the content has taken.
 * @param {ReadonlyArray<Shape>} before
 * @param {ReadonlyArray<Shape>} after
 * @param {Place} place
 * @param {Context} context
 * @returns {{steps: Step[] | null, loose: boolean}}
 */
function stepsOf(before, after, place, context) {
  const matches = matchesOf(before, after, context.index);
  const kept = matches.flatMap(({old}) => (old === null ? [] : [old]));
  const stays = staying(kept);
  const keeps = new Set(kept.map(({at}) => at));
  const gone = before.some((node, at) => shows(node) && !keeps.has(at));
  const results = matches.map((match) => stepOf(match, stays, place, context));
  const steps = results.map(({step}) => step);
  const same =
    steps.length === before.length &&
    steps.every(
      (step, to) => "keep" in step && step.keep === to && step.change === null,
    );
  return {
    steps: same ? null : steps,
    loose: gone || results.some(({loose}) => loose),
  };
}

/**
 * The step of one child of the response.
 * @param {Match} match
 * @param {ReadonlySet<number>} stays
 * @param {Place} place
 * @param {Context} context
 * @returns {{step: Step, loose: boolean}}
 */
function stepOf({node, old}, stays, place, context) {
  if (old === null) {
    return taken(node, place, context);
  }
  const move = !stays.has(old.at);
  if ("text" in node) {
    // A match holds two nodes of one kind.
    const {text} = /** @type {TextShape} */ (old.node);
    return {
      step: {keep: old.at, move, change: node.text === text ? null : node.text},
      loose: words(node.text) !== words(text),
    };
  }
  const {patch, loose} = patchOf(
    /** @type {ElementShape} */ (old.node),
    node,
    place,
    context,
  );
  return {step: {keep: old.at, move, change: patch}, loose};
}

/**
 * The text as the reader sees it: white space does not count.
 * @param {string} text
 * @returns {string}
 */
function words(text) {
  return text.replaceAll(/\s+/g, " ").trim();
}

/**
 * The step of a child that the page takes from the response.
 * @param {Shape} node
 * @param {Place} place
 * @param {Context} context
 * @returns {{step: Step, loose: boolean}}
 */
function taken(node, place, context) {
  if ("text" in node) {
    return {step: {marked: false}, loose: shows(node)};
  }
  context.notes.push(...announced(node));
  const marked = takes(node, place);
  context.rows += Number(marked);
  return {step: {marked}, loose: !marked};
}

/**
 * What the element and the elements below it announce.
 * @param {Shape} node
 * @returns {string[]}
 */
function announced(node) {
  return "text" in node
    ? []
    : [
        valueOf(node, announceAttribute) ?? "",
        ...node.children.flatMap((child) => announced(child)),
      ];
}

/**
 * The same node of the page for each child of the response: the sibling of
 * its kind with its id, or else for a child without an id an equal sibling
 * without one, or else the next sibling of its kind without one.
 * @param {ReadonlyArray<Shape>} before
 * @param {ReadonlyArray<Shape>} after
 * @param {Map<ElementShape, Facts>} index
 * @returns {Match[]}
 */
function matchesOf(before, after, index) {
  const olds = before.map((node, at) => ({at, node, id: identity(node)}));
  const free = new Set(olds);
  /**
   * @param {Match} match
   * @param {Old | undefined} old
   * @returns {Match}
   */
  const claim = (match, old) => {
    if (old === undefined || !free.has(old)) {
      return match;
    }
    free.delete(old);
    return {...match, old};
  };
  const byId = new Map(olds.map((old) => [old.id, old]));
  const named = after
    .map((node) => ({node, id: identity(node), old: null}))
    .map((match) =>
      match.id === "" ? match : claim(match, byId.get(match.id)),
    );

  const open = olds.filter((old) => old.id === "" && free.has(old));
  /** @type {Map<string, Old[]>} */
  const alike = new Map();
  for (const old of open) {
    const key = likeness(old.node, index);
    alike.set(key, [...(alike.get(key) ?? []), old]);
  }
  const equals = named.map((match) =>
    waits(match)
      ? claim(
          match,
          (alike.get(likeness(match.node, index)) ?? []).find(
            (old) => free.has(old) && equal(old.node, match.node, index),
          ),
        )
      : match,
  );

  const rest = open.filter((old) => free.has(old));
  let next = 0;
  return equals.map((match) => {
    if (!waits(match)) {
      return match;
    }
    const kind = kindOf(match.node);
    const old = rest.find((old, at) => at >= next && kindOf(old.node) === kind);
    if (old === undefined) {
      return match;
    }
    next = rest.indexOf(old) + 1;
    return {...match, old};
  });
}

/**
 * Whether a child of the response without an id still has no node of the
 * page.
 * @param {Match} match
 * @returns {boolean}
 */
function waits(match) {
  return match.id === "" && match.old === null;
}

/**
 * The places of the kept children that stay where they are: the others move
 * around them. When the order changed, the elements that stay are as many as
 * the order allows, because a move can cost an element the focus.
 * @param {ReadonlyArray<Old>} kept The kept children in the order of the response.
 * @returns {Set<number>}
 */
function staying(kept) {
  const order = kept.map(({at}) => at);
  if (order.every((at, to) => at > (order[to - 1] ?? -1))) {
    return new Set(order);
  }
  /** @type {Run[]} */
  const runs = [];
  for (const {at, node} of kept) {
    const before = heaviest(runs.filter((run) => run.at < at));
    // One element weighs more than every text together.
    const weight = "text" in node ? 1 : kept.length + 1;
    runs.push({at, weight: weight + (before?.weight ?? 0), before});
  }
  /** @type {Set<number>} */
  const stays = new Set();
  for (let run = heaviest(runs); run !== null; run = run.before) {
    stays.add(run.at);
  }
  return stays;
}

/**
 * @param {ReadonlyArray<Run>} runs
 * @returns {Run | null}
 */
function heaviest(runs) {
  return runs.reduce(
    (/** @type {Run | null} */ best, run) =>
      best === null || run.weight > best.weight ? run : best,
    null,
  );
}
