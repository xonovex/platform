import {describe, expect, it} from "vitest";
import {
  announceAttribute,
  plan,
  type ElementShape,
  type Patch,
  type Shape,
  type Step,
} from "../../../../internal/workflow/html/assets/js/core/morph.js";

type Attributes = Record<string, string>;

/** An element with attributes, or without them, and its children. */
const el = (
  name: string,
  first?: Attributes | Shape | string,
  ...rest: (Shape | string)[]
): ElementShape => {
  const plain =
    typeof first === "object" && !("name" in first || "text" in first);
  const children = plain || first === undefined ? rest : [first, ...rest];
  return {
    name,
    attributes: plain ? Object.entries(first) : [],
    children: children.map((child) =>
      typeof child === "string" ? {text: child} : (child as Shape),
    ),
  };
};

/** A page whose content holds the children. */
const page = (...content: (Shape | string)[]): ElementShape =>
  el("HTML", el("BODY", el("MAIN", ...content)));

const child = (shape: Shape | undefined, at: number): Shape => {
  if (!shape || "text" in shape) throw new Error("the node is no element");
  const found = shape.children[at];
  if (!found) throw new Error(`the element has no child ${String(at)}`);
  return found;
};

/** The tree that the patch makes of the tree of the page. */
const patched = (
  before: Shape,
  after: Shape,
  patch: Patch | string | null,
): Shape => {
  if (patch === null) return before;
  if (typeof patch === "string") return {text: patch};
  if ("text" in before || "text" in after) throw new Error("no element");
  const attributes = new Map(before.attributes);
  for (const [name, value] of patch.attributes) {
    if (value === null) attributes.delete(name);
    else attributes.set(name, value);
  }
  return {
    name: before.name,
    attributes: [...attributes],
    children:
      patch.children?.map((step, to) =>
        "keep" in step
          ? patched(child(before, step.keep), child(after, to), step.change)
          : child(after, to),
      ) ?? before.children,
  };
};

/** The attributes in an order that does not depend on the patch. */
const sorted = (shape: Shape): Shape =>
  "text" in shape
    ? shape
    : {
        name: shape.name,
        attributes: shape.attributes.toSorted(([a], [b]) => a.localeCompare(b)),
        children: shape.children.map((node) => sorted(node)),
      };

/** Plans the morph and checks that it makes the page the response. */
const morphed = (before: ElementShape, after: ElementShape) => {
  const planned = plan(before, after);
  expect(sorted(patched(before, after, planned.patch))).toEqual(sorted(after));
  return planned;
};

/** The steps of the element that the path of child places leads to. */
const stepsAt = (patch: Patch | null, ...path: number[]): readonly Step[] => {
  let current = patch;
  for (const at of path) {
    const step = current?.children?.[at];
    const change = step && "keep" in step ? step.change : null;
    if (change === null || typeof change === "string") {
      throw new Error(`the patch has no element at ${String(at)}`);
    }
    current = change;
  }
  if (!current?.children) throw new Error("the element keeps its children");
  return current.children;
};

/** The steps of the content of a page. */
const contentSteps = (patch: Patch | null): readonly Step[] =>
  stepsAt(patch, 0, 0);

describe("a page that is the response already", () => {
  it("needs no patch", () => {
    const shown = page(el("P", {class: "lede", id: "lede"}, "The same."));
    expect(plan(shown, structuredClone(shown))).toEqual({
      patch: null,
      rows: 0,
      notes: [],
    });
  });

  it("is the same with its attributes in another order", () => {
    const before = el("HTML", {lang: "en", "data-version": "7"});
    const after = el("HTML", {"data-version": "7", lang: "en"});
    expect(plan(before, after).patch).toBeNull();
  });
});

describe("the attributes of an element", () => {
  it("follow the response: set, changed and removed", () => {
    const before = el("HTML", {lang: "en", "data-version": "7", class: "old"});
    const after = el("HTML", {lang: "en", "data-version": "8", dir: "ltr"});
    expect(morphed(before, after).patch).toEqual({
      attributes: [
        ["data-version", "8"],
        ["dir", "ltr"],
        ["class", null],
      ],
      children: null,
      marked: false,
    });
  });
});

describe("the text of the page", () => {
  it("follows the response in the node that the page has", () => {
    const before = el("HTML", el("HEAD", el("TITLE", "Plan")), el("BODY"));
    const after = el(
      "HTML",
      el("HEAD", el("TITLE", "Plan, changed")),
      el("BODY"),
    );
    const {patch, rows} = morphed(before, after);
    expect(stepsAt(patch, 0, 0)).toEqual([
      {keep: 0, move: false, change: "Plan, changed"},
    ]);
    expect(stepsAt(patch)[1]).toEqual({keep: 1, move: false, change: null});
    // The title is no content, so no row changed.
    expect(rows).toBe(0);
  });
});

describe("a place of the content that changed", () => {
  it("is the row that holds the change", () => {
    const before = page(el("SECTION", el("P", "One."), el("P", "Two.")));
    const after = page(el("SECTION", el("P", "One."), el("P", "Two, new.")));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    const section = stepsAt(patch, 0, 0, 0);
    expect(section[0]).toEqual({keep: 0, move: false, change: null});
    expect(section[1]).toMatchObject({keep: 1, change: {marked: true}});
    // The row took the change, so the section around it has no mark.
    expect(contentSteps(patch)[0]).toMatchObject({change: {marked: false}});
  });

  it("is the nearest row or panel around a change below it", () => {
    const before = page(
      el("SECTION", el("TABLE", el("TBODY", el("TR", el("TD", el("B", "a")))))),
    );
    const after = page(
      el("SECTION", el("TABLE", el("TBODY", el("TR", el("TD", el("B", "b")))))),
    );
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    expect(stepsAt(patch, 0, 0, 0, 0, 0)[0]).toMatchObject({
      change: {marked: true},
    });
  });

  it("is the element at the top of the content when no row is around it", () => {
    const before = page(el("DIV", el("SPAN", {class: "old"}, "word")));
    const after = page(el("DIV", el("SPAN", {class: "new"}, "word")));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    expect(contentSteps(patch)[0]).toMatchObject({
      change: {marked: true, children: [{change: {marked: false}}]},
    });
  });

  it("is a row whose own attribute changed", () => {
    const before = page(el("UL", el("LI", {"data-state": "open"}, "Item")));
    const after = page(el("UL", el("LI", {"data-state": "done"}, "Item")));
    expect(morphed(before, after).rows).toBe(1);
  });

  it("is a row that the response brings in", () => {
    const before = page(el("UL", el("LI", "One")));
    const after = page(el("UL", el("LI", "One"), el("LI", "Two")));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    expect(stepsAt(patch, 0, 0, 0)).toEqual([
      {keep: 0, move: false, change: null},
      {marked: true},
    ]);
  });

  it("is the place around an element that is no place and comes in", () => {
    const before = page(el("P", "Text"));
    const after = page(el("P", "Text", el("SPAN", "badge")));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    expect(contentSteps(patch)[0]).toMatchObject({
      change: {marked: true, children: [{keep: 0}, {marked: false}]},
    });
  });

  it("is the place around a text that comes in", () => {
    const before = page(el("P", el("B", "Bold")));
    const after = page(el("P", el("B", "Bold"), " and more"));
    expect(morphed(before, after).rows).toBe(1);
  });

  it("is the place around a node that went", () => {
    const before = page(el("UL", el("LI", "One"), el("LI", "Two")));
    const after = page(el("UL", el("LI", "Two")));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(1);
    expect(contentSteps(patch)[0]).toMatchObject({change: {marked: true}});
  });

  it("is no place outside the content", () => {
    const before = el("HTML", el("BODY", el("FOOTER", el("P", "Read 14:02"))));
    const after = el("HTML", el("BODY", el("FOOTER", el("P", "Read 14:03"))));
    expect(morphed(before, after).rows).toBe(0);
  });
});

describe("white space", () => {
  it("is no change that the reader sees, in a text", () => {
    const before = page(el("P", "Two  words\n"));
    const after = page(el("P", " Two words"));
    const {patch, rows} = morphed(before, after);
    expect(rows).toBe(0);
    expect(contentSteps(patch)[0]).toMatchObject({
      change: {marked: false, children: [{change: " Two words"}]},
    });
  });

  it("is no change that the reader sees, as a node that comes or goes", () => {
    const before = page(el("UL", "\n", el("LI", "One")));
    const after = page(el("UL", el("LI", "One"), "\n", "\n"));
    expect(morphed(before, after).rows).toBe(0);
  });
});

describe("the node of the page for a node of the response", () => {
  it("is the sibling with its id, wherever it stands", () => {
    const a = el("LI", {id: "a"}, "A");
    const b = el("LI", {id: "b"}, "B");
    const c = el("LI", {id: "c"}, "C");
    const {patch} = morphed(page(el("UL", a, b, c)), page(el("UL", c, a, b)));
    // Two of the three stay, and the third moves around them.
    expect(stepsAt(patch, 0, 0, 0)).toEqual([
      {keep: 2, move: true, change: null},
      {keep: 0, move: false, change: null},
      {keep: 1, move: false, change: null},
    ]);
  });

  it("is never a sibling with another id or without one", () => {
    const before = page(el("UL", el("LI", {id: "a"}, "A"), el("LI", "plain")));
    const after = page(el("UL", el("LI", {id: "b"}, "A"), el("LI", "plain")));
    const {patch} = morphed(before, after);
    expect(stepsAt(patch, 0, 0, 0)).toEqual([
      {marked: true},
      {keep: 1, move: false, change: null},
    ]);
  });

  it("is one sibling only for an id that the response has two times", () => {
    const before = page(el("P", {id: "a"}, "A"));
    const after = page(el("P", {id: "a"}, "A"), el("P", {id: "a"}, "A"));
    expect(contentSteps(morphed(before, after).patch)).toEqual([
      {keep: 0, move: false, change: null},
      {marked: true},
    ]);
  });

  it("is not a sibling of another kind with the same id", () => {
    const before = page(el("a", {id: "x", href: "/"}, "link"));
    const after = page(el("A", {id: "x", href: "/"}, "link"));
    expect(contentSteps(morphed(before, after).patch)).toEqual([
      {marked: true},
    ]);
  });

  it("is an equal sibling before it is the next of its kind", () => {
    const before = page(el("P", "One"), el("P", "Two"));
    const after = page(el("P", "New"), el("P", "One"), el("P", "Two"));
    expect(contentSteps(morphed(before, after).patch)).toEqual([
      {marked: true},
      {keep: 0, move: false, change: null},
      {keep: 1, move: false, change: null},
    ]);
  });

  it("is each of two equal siblings one time", () => {
    const before = page(el("P", "Same"), el("P", "Same"));
    const after = page(el("P", "Same"), el("P", "Same"), el("P", "Same"));
    expect(contentSteps(morphed(before, after).patch)).toEqual([
      {keep: 0, move: false, change: null},
      {keep: 1, move: false, change: null},
      {marked: true},
    ]);
  });

  it("is else the next sibling of its kind, in the order of the page", () => {
    const before = page(el("P", "One"), el("DIV", "x"), el("P", "Two"));
    const after = page(el("P", "One, new"), el("P", "Two, new"), el("H2", "T"));
    const {patch, rows} = morphed(before, after);
    expect(contentSteps(patch)).toMatchObject([
      {keep: 0, move: false, change: {marked: true}},
      {keep: 2, move: false, change: {marked: true}},
      {marked: true},
    ]);
    expect(rows).toBe(3);
  });

  it("is no sibling that stands before the one of the node before it", () => {
    const before = page(el("P", "One"), el("H2", "Head"));
    const after = page(el("H2", "Head, new"), el("P", "One, new"));
    // The heading takes the last node of the page, so no node is left for
    // the paragraph after it.
    expect(contentSteps(morphed(before, after).patch)).toMatchObject([
      {keep: 1, change: {marked: true}},
      {marked: true},
    ]);
  });
});

describe("the kept nodes that move", () => {
  it("are the texts before the elements", () => {
    const a = el("B", {id: "a"}, "A");
    const before = page(el("P", "x", "y", a));
    const after = page(el("P", a, "x", "y"));
    // The two texts can stay, and so can the element: the element stays,
    // because a move can cost an element the focus.
    const {patch, rows} = morphed(before, after);
    expect(stepsAt(patch, 0, 0, 0)).toEqual([
      {keep: 2, move: false, change: null},
      {keep: 0, move: true, change: null},
      {keep: 1, move: true, change: null},
    ]);
    // Another order alone is no change of a row.
    expect(rows).toBe(0);
  });

  it("are as few as the new order allows", () => {
    const items = ["a", "b", "c", "d"].map((id) => el("LI", {id}, id));
    const [a, b, c, d] = items as [Shape, Shape, Shape, Shape];
    const {patch} = morphed(
      page(el("UL", a, b, c, d)),
      page(el("UL", d, c, a, b)),
    );
    expect(
      stepsAt(patch, 0, 0, 0).map((step) => "keep" in step && step.move),
    ).toEqual([true, true, false, false]);
  });
});

describe("what the scripts own of an element", () => {
  it("stays when the response has another value or none", () => {
    const before = page(
      el("DETAILS", {id: "d", "data-script-owns": "open", open: ""}, "Body"),
      el("BUTTON", {
        "data-script-owns": "hidden aria-pressed",
        "aria-pressed": "true",
      }),
      el("DETAILS", {id: "e", "data-script-owns": "open"}, "Body"),
    );
    const after = page(
      el("DETAILS", {id: "d"}, "Body"),
      el("BUTTON", {
        "data-script-owns": "hidden aria-pressed",
        "aria-pressed": "false",
        hidden: "",
      }),
      el("DETAILS", {id: "e", open: ""}, "Body"),
    );
    expect(plan(before, after)).toEqual({patch: null, rows: 0, notes: []});
  });

  it("stays while the other attributes follow the response", () => {
    const before = page(
      el("DETAILS", {
        id: "d",
        "data-script-owns": "open",
        open: "",
        class: "a",
      }),
    );
    const after = page(el("DETAILS", {id: "d", class: "b"}));
    expect(contentSteps(plan(before, after).patch)).toEqual([
      {
        keep: 0,
        move: false,
        change: {attributes: [["class", "b"]], children: null, marked: true},
      },
    ]);
  });

  it("holds the children that a script wrote", () => {
    const owns = {"data-script-owns": "title children", datetime: "2026-11-28"};
    const before = page(
      el("P", el("TIME", {...owns, title: "local"}, "1 minute ago")),
    );
    const same = page(el("P", el("TIME", owns, "less than a minute ago")));
    expect(plan(before, same).patch).toBeNull();

    const later = page(
      el(
        "P",
        el("TIME", {...owns, datetime: "2026-11-29"}, "less than a minute ago"),
      ),
    );
    expect(stepsAt(plan(before, later).patch, 0, 0, 0)).toEqual([
      {
        keep: 0,
        move: false,
        change: {
          attributes: [["datetime", "2026-11-29"]],
          children: null,
          marked: false,
        },
      },
    ]);
  });

  it("is named by the page, not by the response", () => {
    const before = page(
      el(
        "P",
        {"data-script-owns": "data-changed", "data-changed": "new"},
        "Row",
      ),
    );
    const after = page(el("P", "Row"));
    expect(plan(before, after).patch).toBeNull();
    // The element of the response owns nothing on the page.
    const claims = page(
      el("P", {"data-script-owns": "class", class: "b"}, "Row"),
    );
    expect(
      contentSteps(plan(page(el("P", {class: "a"}, "Row")), claims).patch),
    ).toMatchObject([{change: {attributes: [["class", "b"]]}}]);
  });
});

describe("what the page announces", () => {
  it("is named in one attribute", () => {
    expect(announceAttribute).toBe("data-announce");
  });

  it("is the value of an element that the response brings in", () => {
    const notice = el(
      "DIV",
      {"data-announce": "The bundle is out of date."},
      "Old",
    );
    const before = el("HTML", el("BODY", el("MAIN")));
    const after = el(
      "HTML",
      el(
        "BODY",
        el("DIV", el("P", "intro"), notice, structuredClone(notice)),
        el("MAIN"),
      ),
    );
    expect(morphed(before, after).notes).toEqual([
      "The bundle is out of date.",
    ]);
  });

  it("is the value that changed on an element of the page", () => {
    const before = page(el("DIV", {"data-announce": "One run."}, "x"));
    const after = page(el("DIV", {"data-announce": "Two runs."}, "x"));
    expect(morphed(before, after).notes).toEqual(["Two runs."]);
  });

  it("is nothing for a value that went", () => {
    const before = page(el("DIV", {"data-announce": "One run."}, "x"));
    const after = page(el("DIV", "x"));
    expect(morphed(before, after).notes).toEqual([]);
  });
});
