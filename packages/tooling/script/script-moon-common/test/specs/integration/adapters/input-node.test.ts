import {afterEach, describe, expect, it, vi} from "vitest";

const {readFileSyncMock} = vi.hoisted(() => ({
  readFileSyncMock: vi.fn<(...args: readonly unknown[]) => string>(),
}));

vi.mock("node:fs", () => ({readFileSync: readFileSyncMock}));

// The test runner owns the real standard input, so the case checks that the
// adapter reads descriptor 0 as UTF-8 to its end.
describe("processInput", () => {
  afterEach(() => {
    vi.clearAllMocks();
  });

  it("reads all of descriptor 0 as UTF-8", async () => {
    readFileSyncMock.mockReturnValue("rows\n");
    const {processInput} =
      await import("../../../../src/adapters/input-node.js");

    expect(processInput.readAll()).toBe("rows\n");
    expect(readFileSyncMock).toHaveBeenCalledWith(0, "utf8");
  });
});
