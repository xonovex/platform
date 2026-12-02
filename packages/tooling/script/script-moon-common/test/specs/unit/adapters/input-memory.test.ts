import {describe, expect, it} from "vitest";
import {memoryInput} from "../../../../src/adapters/input-memory.js";

describe("memoryInput", () => {
  it("returns the text it holds on each read", () => {
    const input = memoryInput("a\tb\n");

    expect(input.readAll()).toBe("a\tb\n");
    expect(input.readAll()).toBe("a\tb\n");
  });
});
