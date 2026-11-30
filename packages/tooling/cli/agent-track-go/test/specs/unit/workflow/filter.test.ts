import {describe, expect, it} from "vitest";
import {
  askedOf,
  counted,
  found,
  isAsking,
  nothing,
  only,
  recordOf,
  searchOf,
  served,
  toggled,
  worded,
} from "../../../../internal/workflow/html/assets/js/core/filter.js";

const asked = (words: string, ...chosen: string[]) => ({
  words,
  chosen: new Set(chosen),
});

const records = [
  recordOf("Refund window  settled", "state:settled owner:payments"),
  recordOf("Señor Müller décide", "state:not-settled owner:web"),
  recordOf("The old REFUND window", "state:deprecated owner:payments"),
  recordOf("A record without a trait", null),
];

const groups = [
  {records: [0, 1], folded: false},
  {records: [2], folded: true},
  {records: [3], folded: true},
  {records: [], folded: false},
];

describe("a reader who asks nothing", () => {
  it("sees every record and every group as the page has them", () => {
    expect(isAsking(nothing)).toBe(false);
    expect(isAsking(asked("  \t"))).toBe(false);
    expect(found(asked(" "), records, groups)).toEqual({
      records: [true, true, true, true],
      groups: [true, true, true, true],
      opened: [false, false, false, false],
      count: 4,
    });
  });

  it("reads the number of the records", () => {
    expect(counted(60, 60, "decisions", false)).toBe("60 decisions");
  });
});

describe("the words of the reader", () => {
  it("find the records that hold every word", () => {
    expect(isAsking(asked("refund"))).toBe(true);
    expect(found(asked("window refund"), records, groups).records).toEqual([
      true,
      false,
      true,
      false,
    ]);
    expect(found(asked("refund old"), records, groups).records).toEqual([
      false,
      false,
      true,
      false,
    ]);
  });

  it("match whatever the case and the diacritics", () => {
    expect(found(asked("SENOR muller"), records, groups).count).toBe(1);
    expect(found(asked("décide"), records, groups).records[1]).toBe(true);
    expect(found(asked("Réfund"), records, groups).count).toBe(2);
  });

  it("hide a group without a match and open a folded group with one", () => {
    expect(found(asked("refund"), records, groups)).toEqual({
      records: [true, false, true, false],
      groups: [true, true, false, false],
      opened: [false, true, false, false],
      count: 2,
    });
  });

  it("are counted with the number of the records", () => {
    expect(counted(12, 60, "decisions", true)).toBe("12 of 60 decisions");
    expect(counted(0, 60, "decisions", true)).toBe("0 of 60 decisions");
  });
});

describe("the chosen values of the facets", () => {
  it("find the records with one of the chosen values of a facet", () => {
    const chosen = asked("", "state:settled", "state:deprecated");
    expect(isAsking(chosen)).toBe(true);
    expect(found(chosen, records, groups).records).toEqual([
      true,
      false,
      true,
      false,
    ]);
  });

  it("find the records with a chosen value of each facet", () => {
    const chosen = asked("", "state:settled", "state:not-settled", "owner:web");
    expect(found(chosen, records, groups).records).toEqual([
      false,
      true,
      false,
      false,
    ]);
  });

  it("narrow what the words find", () => {
    const both = asked("refund", "state:deprecated");
    expect(found(both, records, groups).records).toEqual([
      false,
      false,
      true,
      false,
    ]);
  });

  it("find no record for a value that no record has", () => {
    expect(found(asked("", "settled"), records, groups).count).toBe(0);
    expect(recordOf("A", undefined).traits.size).toBe(0);
    expect([...recordOf("A", " a:b\n c:d ").traits]).toEqual(["a:b", "c:d"]);
  });
});

describe("what the reader asks after a change", () => {
  it("holds the words of the field and keeps the chosen values", () => {
    const next = worded(asked("old", "state:settled"), "new words");
    expect(next.words).toBe("new words");
    expect([...next.chosen]).toEqual(["state:settled"]);
  });

  it("holds a pressed value, and no longer holds one pressed again", () => {
    const first = asked("a", "state:settled");
    const more = toggled(first, "state:deprecated");
    expect([...more.chosen]).toEqual(["state:settled", "state:deprecated"]);
    expect([...toggled(more, "state:settled").chosen]).toEqual([
      "state:deprecated",
    ]);
    expect(more.words).toBe("a");
    expect([...first.chosen]).toEqual(["state:settled"]);
  });

  it("holds one value of the facet that a link sets", () => {
    const first = asked("a", "skill:alpha", "skill:bravo", "state:settled");
    const next = only(first, "skill:charlie");
    expect([...next.chosen]).toEqual(["state:settled", "skill:charlie"]);
    expect(next.words).toBe("a");
    expect([...only(nothing, "skill:alpha").chosen]).toEqual(["skill:alpha"]);
  });
});

describe("the query of the address", () => {
  it("asks nothing when it has no parameter of the filter", () => {
    expect(askedOf("")).toEqual(nothing);
    expect(askedOf("?")).toEqual(nothing);
    expect(askedOf("?focus=work/a&open=decisions")).toEqual(nothing);
  });

  it("holds the words and each chosen value", () => {
    const got = askedOf(
      "?focus=a&find=refund+w%C3%AFndow&find-state=settled&find-state=not-settled&find-skill=&finder=x",
    );
    expect(got.words).toBe("refund wïndow");
    expect([...got.chosen]).toEqual(["state:settled", "state:not-settled"]);
  });

  it("reads a part that is no valid encoding as its own text", () => {
    expect(askedOf("?find=100%").words).toBe("100%");
    expect(askedOf("?find").words).toBe("");
    expect(askedOf("?find=a=b").words).toBe("a=b");
    expect(askedOf("?=x&find=y").words).toBe("y");
  });

  it("is written with the words, then each chosen value", () => {
    expect(searchOf("", nothing)).toBe("");
    expect(searchOf("", asked("  refund wïndow & more "))).toBe(
      "?find=refund+w%C3%AFndow+%26+more",
    );
    expect(
      searchOf("", asked("", "state:not-settled", "skill:using-git")),
    ).toBe("?find-state=not-settled&find-skill=using-git");
    expect(searchOf("?find=old", asked(" ", "state:settled"))).toBe(
      "?find-state=settled",
    );
  });

  it("keeps every parameter that is not of the filter as it is", () => {
    expect(
      searchOf(
        "?focus=work%2Fa&find=old&open=x&find-state=settled",
        asked("new"),
      ),
    ).toBe("?focus=work%2Fa&open=x&find=new");
    expect(searchOf("?focus=a&find=old", nothing)).toBe("?focus=a");
  });

  it("gives back what the reader asks", () => {
    const first = asked("señor  müller", "state:not-settled", "skill:a b");
    const again = askedOf(searchOf("?focus=a", first));
    expect(again.words).toBe("señor  müller");
    expect([...again.chosen]).toEqual([...first.chosen]);
  });
});

describe("the query that the server reads", () => {
  it("is the query without the parameters of the filter", () => {
    expect(served("")).toBe("");
    expect(served("?find=refund&find-state=settled")).toBe("");
    expect(served("?focus=work/a&find=refund&open=b")).toBe(
      "?focus=work/a&open=b",
    );
  });
});
