import {memoryFileSystem} from "@xonovex/script-moon-common/adapters/file-system-memory";
import {describe, expect, it, vi} from "vitest";
import {checkInstalledCli} from "../../../src/installed-cli.js";

const launcher = "/repo/agent-example-go";
const core = "/repo/shared-core";
const platform = "linux-x64";
const binary = `${launcher}-${platform}`;

const manifests = {
  [launcher]: {
    name: "@xonovex/agent-example-go",
    version: "1.0.0",
    dependencies: {"@xonovex/core": "2.0.0"},
    optionalDependencies: {"@xonovex/agent-example-go-linux-x64": "1.0.0"},
  },
  [core]: {name: "@xonovex/core", version: "2.0.0"},
  [binary]: {name: "@xonovex/agent-example-go-linux-x64", version: "1.0.0"},
};

const check = (changed: Readonly<Record<string, unknown>>, version: string) => {
  const fs = memoryFileSystem({
    files: Object.fromEntries(
      Object.entries({...manifests, ...changed}).map(([root, pkg]) => [
        `${root}/package.json`,
        JSON.stringify(pkg),
      ]),
    ),
  });
  const run = vi.fn(() => version);
  return {
    run,
    verify: () => checkInstalledCli(launcher, core, platform, fs, run),
  };
};

describe("checkInstalledCli", () => {
  it.each([
    [{[core]: {version: "2.0.0"}}, "must declare a name and a version"],
    [
      {[core]: {...manifests[core], version: "3.0.0"}},
      "must depend on @xonovex/core@3.0.0",
    ],
    [
      {[launcher]: {...manifests[launcher], optionalDependencies: {}}},
      "as an optional dependency",
    ],
    [
      {[binary]: {...manifests[binary], version: "1.1.0"}},
      "must provide @xonovex/agent-example-go-linux-x64@1.0.0",
    ],
  ])("rejects a mismatched release before installing", (changed, error) => {
    const {run, verify} = check(changed, "");
    expect(verify).toThrow(error);
    expect(run).not.toHaveBeenCalled();
  });

  it("rejects an installed command that reports the wrong version", () => {
    const {verify} = check({}, "agent-example version dev\n");
    expect(verify).toThrow('Expected "agent-example version 1.0.0"');
  });
});
