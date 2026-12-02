import assert from "node:assert/strict";
import {test} from "node:test";
import {
  selectTools,
  vendorHashFromBuildLog,
  withVendorHash,
} from "../../../nix-vendor-hash.mjs";

const mismatchLog = `error: hash mismatch in fixed-output derivation '/nix/store/x-agent-eval-0.1.0-go-modules.drv':
         specified: sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
            got:    sha256-BEnluYMz/CZFzEvb8UBYDVcNMytrreR14zopFjRVI0U=
error: Cannot build '/nix/store/y-agent-eval-0.1.0-go-modules.drv'.
`;

const tools = {
  "agent-eval": {directory: "eval", vendorHash: "old"},
  "agent-audit": {directory: "audit", vendorHash: "old"},
};

test("the hash that the build got becomes the vendor hash", () => {
  assert.equal(
    vendorHashFromBuildLog(mismatchLog),
    "sha256-BEnluYMz/CZFzEvb8UBYDVcNMytrreR14zopFjRVI0U=",
  );
});

test("a build log without a got hash is an error that keeps the log", () => {
  assert.throws(
    () => vendorHashFromBuildLog("error: unable to download\n"),
    /found 0:\nerror: unable to download/,
  );
});

test("no name selects every tool in name order", () => {
  assert.deepEqual(selectTools(tools, []), ["agent-audit", "agent-eval"]);
});

test("a named tool selects only that tool", () => {
  assert.deepEqual(selectTools(tools, ["agent-eval"]), ["agent-eval"]);
});

test("an unknown name is an error that lists the tools", () => {
  assert.throws(
    () => selectTools(tools, ["agent-x"]),
    /Unknown tool agent-x\. The tools are agent-audit, agent-eval\./,
  );
});

test("a new vendor hash changes only its own tool", () => {
  assert.deepEqual(withVendorHash(tools, "agent-eval", "new"), {
    "agent-eval": {directory: "eval", vendorHash: "new"},
    "agent-audit": {directory: "audit", vendorHash: "old"},
  });
});
