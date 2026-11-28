import {describe, expect, it} from "vitest";
import {
  partInView,
  partNamed,
} from "../../../../internal/workflow/html/assets/js/core/outline.js";

const line = 73;
const scrolling = {height: 800, above: 400, below: 2000};

describe("the part of a page that the reader has in view", () => {
  it("is none above the first part", () => {
    expect(
      partInView(
        [
          {id: "status", top: 300, line},
          {id: "criteria", top: 900, line},
        ],
        {height: 800, above: 0, below: 2400},
        "",
      ),
    ).toBeNull();
    expect(partInView([], scrolling, "")).toBeNull();
  });

  it("is the part that reached the line of a link last", () => {
    expect(
      partInView(
        [
          {id: "status", top: -600, line},
          {id: "criteria", top: 40, line},
          {id: "description", top: 500, line},
        ],
        scrolling,
        "",
      ),
    ).toBe("criteria");
  });

  it("is a part from the moment a link puts it on its line", () => {
    const status = {id: "status", top: -200, line};
    expect(
      partInView([status, {id: "criteria", top: 73.6, line}], scrolling, ""),
    ).toBe("criteria");
    expect(
      partInView([status, {id: "criteria", top: 75, line}], scrolling, ""),
    ).toBe("status");
  });

  it("is the later of two parts at one place", () => {
    expect(
      partInView(
        [
          {id: "findings", top: 10, line},
          {id: "first-finding", top: 10, line},
        ],
        scrolling,
        "",
      ),
    ).toBe("first-finding");
  });

  it("does not depend on the order of the parts in the outline", () => {
    expect(
      partInView(
        [
          {id: "third", top: 60, line},
          {id: "first", top: -900, line},
          {id: "second", top: -300, line},
        ],
        scrolling,
        "",
      ),
    ).toBe("third");
  });

  it("is the last part of the window at the end of the page", () => {
    const places = [
      {id: "description", top: -900, line},
      {id: "history", top: 420, line},
      {id: "record", top: 640, line},
      {id: "below", top: 800, line},
    ];
    expect(partInView(places, {height: 800, above: 2400, below: 0.5}, "")).toBe(
      "record",
    );
    expect(partInView(places, {height: 800, above: 2400, below: 40}, "")).toBe(
      "description",
    );
  });

  it("is the part that the address names at the end of the page, when the window shows it", () => {
    const places = [
      {id: "description", top: -900, line},
      {id: "history", top: 420, line},
      {id: "record", top: 640, line},
      {id: "below", top: 800, line},
    ];
    const end = {height: 800, above: 2400, below: 0};
    expect(partInView(places, end, "history")).toBe("history");
    // A part above or below the window is not the part in view.
    expect(partInView(places, end, "description")).toBe("record");
    expect(partInView(places, end, "below")).toBe("record");
    expect(partInView(places, end, "gone")).toBe("record");
    // Before the end the part that the address names reaches its line.
    expect(
      partInView(places, {height: 800, above: 2400, below: 40}, "history"),
    ).toBe("description");
  });

  it("is none on a page that does not scroll, until the address names a part", () => {
    const still = {height: 800, above: 0, below: 0};
    const places = [{id: "record", top: 500, line}];
    expect(partInView(places, still, "")).toBeNull();
    expect(partInView(places, still, "record")).toBe("record");
  });

  it("is named by the fragment of an address", () => {
    expect(partNamed("")).toBe("");
    expect(partNamed("#criteria")).toBe("criteria");
    expect(partNamed("#flow-work%2Frefund-api")).toBe("flow-work/refund-api");
    expect(partNamed("#100%")).toBe("100%");
  });
});
