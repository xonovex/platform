import {describe, expect, it} from "vitest";
import {
  ownedChildren,
  ownedNames,
  owning,
  ownsAttribute,
  releasing,
} from "../../../../internal/workflow/html/assets/js/core/owned.js";

describe("what the scripts own of an element", () => {
  it("is named in one attribute of the element", () => {
    expect(ownsAttribute).toBe("data-script-owns");
    expect(ownedChildren).toBe("children");
  });

  it("is a list of names with spaces between them", () => {
    expect(ownedNames("hidden  aria-pressed\nchildren ")).toEqual([
      "hidden",
      "aria-pressed",
      "children",
    ]);
  });

  it("is nothing for an element without the attribute", () => {
    expect(ownedNames(null)).toEqual([]);
    expect(ownedNames(undefined)).toEqual([]);
    expect(ownedNames("")).toEqual([]);
  });
});

describe("a behavior that takes a name", () => {
  it("adds it to the names of the element", () => {
    expect(owning(null, "open")).toBe("open");
    expect(owning("hidden", "open")).toBe("hidden open");
  });

  it("keeps a name that the element has", () => {
    expect(owning("hidden open", "open")).toBe("hidden open");
  });
});

describe("a behavior that gives a name back", () => {
  it("leaves the other names", () => {
    expect(releasing("hidden data-changed open", "data-changed")).toBe(
      "hidden open",
    );
    expect(releasing("hidden", "open")).toBe("hidden");
  });

  it("leaves nothing when the name was the only one", () => {
    expect(releasing("data-changed", "data-changed")).toBe("");
    expect(releasing(null, "data-changed")).toBe("");
  });
});
