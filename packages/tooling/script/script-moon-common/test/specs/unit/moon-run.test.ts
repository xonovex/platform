import {describe, expect, it} from "vitest";
import {moonRunArguments} from "../../../src/moon-run.js";

describe("moonRunArguments", () => {
  it("runs the targets alone when the request sets nothing else", () => {
    expect(moonRunArguments({targets: ["a:build", "b:build"]})).toEqual([
      "run",
      "a:build",
      "b:build",
    ]);
  });

  it("adds the color, the concurrency and the affected range", () => {
    expect(
      moonRunArguments({
        targets: ["a:ci-publish"],
        affected: {base: "abc", head: "HEAD"},
        concurrency: 1,
        color: true,
      }),
    ).toEqual([
      "run",
      "--color",
      "--concurrency",
      "1",
      "--base",
      "abc",
      "--head",
      "HEAD",
      "a:ci-publish",
    ]);
  });

  it("adds no color flag when color is off", () => {
    expect(moonRunArguments({targets: ["a:b"], color: false})).toEqual([
      "run",
      "a:b",
    ]);
  });
});
