// Refreshes the vendorHash of each Go tool in nix/cli-tools.json, or of the
// tools named as arguments. Nix reports the hash of a module set only when the
// declared one is wrong, so the script clears it and builds the module set.
import {spawnSync} from "node:child_process";
import {readFileSync, writeFileSync} from "node:fs";
import {
  selectTools,
  vendorHashFromBuildLog,
  withVendorHash,
} from "./nix-vendor-hash.mjs";

const file = "nix/cli-tools.json";
const read = () => JSON.parse(readFileSync(file, "utf8"));
const write = (tools) =>
  writeFileSync(file, `${JSON.stringify(tools, null, 2)}\n`);

try {
  for (const name of selectTools(read(), process.argv.slice(2))) {
    const before = read();
    write(withVendorHash(before, name, ""));
    const build = spawnSync(
      "nix",
      ["build", "--no-link", `.#${name}.goModules`],
      {encoding: "utf8"},
    );
    let vendorHash;
    try {
      vendorHash = vendorHashFromBuildLog(build.stderr);
    } catch (error) {
      write(before);
      throw error;
    }
    write(withVendorHash(before, name, vendorHash));
    console.log(`${name}: ${vendorHash}`);
  }
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
