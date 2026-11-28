import {describe, expect, it} from "vitest";
import {
  choicesKey,
  choicesText,
  chosen,
  isOpen,
  startsOpen,
  storedChoices,
} from "../../../../internal/workflow/html/assets/js/core/disclosure.js";

describe("the key of the choices", () => {
  it("names the path of the page, so each page keeps its own choices", () => {
    expect(choicesKey("/work/")).toBe("agent-cli-workflow-disclosures:/work/");
    expect(choicesKey("/log/")).not.toBe(choicesKey("/work/"));
  });
});

describe("the stored choices", () => {
  it("come back as the reader made them", () => {
    const choices = chosen(chosen(new Map(), "details", true), "trace", false);
    expect(storedChoices(choicesText(choices))).toEqual(choices);
  });

  it.each([
    ["nothing", null],
    ["no JSON", "{"],
    ["a list", "[true]"],
    ["a text", '"open"'],
    ["no record", "null"],
  ])("are empty for %s", (_, stored) => {
    expect(storedChoices(stored).size).toBe(0);
  });

  it("leave out an entry that is no choice", () => {
    expect(storedChoices('{"details":true,"trace":"yes","history":1}')).toEqual(
      new Map([["details", true]]),
    );
  });
});

describe("a choice of the reader", () => {
  it("leaves the choices before it as they were", () => {
    const before = new Map([["details", true]]);
    const after = chosen(before, "details", false);
    expect(before.get("details")).toBe(true);
    expect(after.get("details")).toBe(false);
  });
});

describe("the start of a disclosure", () => {
  it("is the state of the server", () => {
    for (const narrow of [true, false]) {
      expect(startsOpen(true, false, narrow)).toBe(true);
      expect(startsOpen(false, false, narrow)).toBe(false);
    }
  });

  it("is closed in a wide window for a disclosure of a narrow window", () => {
    expect(startsOpen(true, true, true)).toBe(true);
    expect(startsOpen(true, true, false)).toBe(false);
    expect(startsOpen(false, true, true)).toBe(false);
  });
});

describe("the state of a disclosure", () => {
  it("is the state of the server without a choice", () => {
    expect(isOpen(new Map(), "failing", true)).toBe(true);
    expect(isOpen(new Map(), "passed", false)).toBe(false);
  });

  it("is the choice of the reader against the state of the server", () => {
    expect(isOpen(new Map([["failing", false]]), "failing", true)).toBe(false);
    expect(isOpen(new Map([["passed", true]]), "passed", false)).toBe(true);
  });
});
