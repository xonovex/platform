import {describe, expect, it} from "vitest";
import {neighborsOf} from "../../../../internal/workflow/html/assets/js/core/neighbors.js";

const links = [
  {from: "research", to: "plan"},
  {from: "plan", to: "work"},
  {from: "decision", to: "work"},
  {from: "work", to: "verdict"},
  {from: "work", to: "work"},
];

describe("the neighbors of a box of a drawing", () => {
  it("are the lines to and from the box and the boxes at their other ends", () => {
    expect(neighborsOf(links, "plan")).toEqual({
      lines: [0, 1],
      boxes: new Set(["research", "work"]),
    });
  });

  it("leave out the box itself when a line starts and ends at it", () => {
    expect(neighborsOf(links, "work")).toEqual({
      lines: [1, 2, 3, 4],
      boxes: new Set(["plan", "decision", "verdict"]),
    });
  });

  it("are none for a box without a line", () => {
    expect(neighborsOf(links, "seed")).toEqual({lines: [], boxes: new Set()});
    expect(neighborsOf([], "plan")).toEqual({lines: [], boxes: new Set()});
  });
});
