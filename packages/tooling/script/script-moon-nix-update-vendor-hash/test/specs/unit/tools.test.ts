import {describe, expect, it} from "vitest";
import {
  parseTools,
  renderTools,
  selectTools,
  vendorHashFromBuildLog,
  withVendorHash,
} from "../../../src/tools.js";

const mismatchLog = `error: hash mismatch in fixed-output derivation '/nix/store/x-agent-eval-0.1.0-go-modules.drv':
         specified: sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
            got:    sha256-BEnluYMz/CZFzEvb8UBYDVcNMytrreR14zopFjRVI0U=
error: Cannot build '/nix/store/y-agent-eval-0.1.0-go-modules.drv'.
`;

const tools = {
  "agent-eval": {directory: "eval", versionPackage: "main", vendorHash: "old"},
  "agent-audit": {
    directory: "audit",
    versionPackage: "internal/cmd",
    vendorHash: "old",
  },
};

describe("vendorHashFromBuildLog", () => {
  it("returns the hash that the build got", () => {
    expect(vendorHashFromBuildLog(mismatchLog)).toBe(
      "sha256-BEnluYMz/CZFzEvb8UBYDVcNMytrreR14zopFjRVI0U=",
    );
  });

  it("fails with the log when the build got no hash", () => {
    expect(() => vendorHashFromBuildLog("error: unable to download\n")).toThrow(
      /found 0:\nerror: unable to download/,
    );
  });

  it("fails when the log holds more than one hash", () => {
    expect(() => vendorHashFromBuildLog(mismatchLog + mismatchLog)).toThrow(
      /found 2:/,
    );
  });
});

describe("selectTools", () => {
  it("selects every tool in name order when no name is given", () => {
    expect(selectTools(tools, [])).toEqual(["agent-audit", "agent-eval"]);
  });

  it("selects only the named tools", () => {
    expect(selectTools(tools, ["agent-eval"])).toEqual(["agent-eval"]);
  });

  it("fails on an unknown name and lists the tools", () => {
    expect(() => selectTools(tools, ["agent-x"])).toThrow(
      "Unknown tool agent-x. The tools are agent-audit, agent-eval.",
    );
  });
});

describe("withVendorHash", () => {
  it("changes only the hash of its own tool", () => {
    expect(withVendorHash(tools, "agent-eval", "new")).toEqual({
      ...tools,
      "agent-eval": {...tools["agent-eval"], vendorHash: "new"},
    });
  });

  it("fails on an unknown tool", () => {
    expect(() => withVendorHash(tools, "agent-x", "new")).toThrow(
      "Unknown tool agent-x",
    );
  });
});

describe("parseTools and renderTools", () => {
  it("read back what they write, with keys they do not name", () => {
    const withExtra = {
      ...tools,
      "agent-eval": {...tools["agent-eval"], note: "kept"},
    };
    expect(parseTools(renderTools(withExtra), "tools.json")).toEqual(withExtra);
  });

  it("end the file with a newline", () => {
    expect(renderTools(tools).endsWith("}\n")).toBe(true);
  });

  it("fail on text that is not JSON", () => {
    expect(() => parseTools("{", "nix/cli-tools.json")).toThrow(
      "nix/cli-tools.json is not valid JSON",
    );
  });

  it("fail on a tool without a directory", () => {
    expect(() =>
      parseTools(
        JSON.stringify({"agent-x": {versionPackage: "main", vendorHash: ""}}),
        "nix/cli-tools.json",
      ),
    ).toThrow(/^nix\/cli-tools\.json: .*directory/s);
  });
});
