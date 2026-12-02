import {afterEach, describe, expect, it, vi} from "vitest";

const {mainMock} = vi.hoisted(() => ({
  mainMock: vi.fn<(...args: readonly unknown[]) => number>(),
}));

vi.mock("../../../src/mirror-manifest.js", () => ({main: mainMock}));

const originalExitCode = process.exitCode;

afterEach(() => {
  process.exitCode = originalExitCode;
  vi.resetModules();
  vi.clearAllMocks();
});

describe("mirror manifest entry point", () => {
  it("passes the arguments and reports the exit code main returns", async () => {
    mainMock.mockReturnValue(2);

    await import("../../../src/index.js");

    expect(mainMock).toHaveBeenCalledOnce();
    expect(mainMock.mock.calls[0]?.[0]).toEqual(process.argv.slice(2));
    expect(process.exitCode).toBe(2);
  });
});
