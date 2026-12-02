import {join} from "node:path";
import {parseCliArgs} from "@xonovex/script-moon-common/cli-args";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import type {Output} from "@xonovex/script-moon-common/output";
import {findWorkspaceRoot} from "@xonovex/script-moon-common/workspace";
import {
  parseTools,
  renderTools,
  selectTools,
  vendorHashFromBuildLog,
  withVendorHash,
} from "./tools.js";

export interface UpdateVendorHashDependencies {
  /** Builds the Go module set of a tool in rootDir and returns the build log. */
  readonly buildGoModules: (rootDir: string, tool: string) => string;
  readonly fs: FileSystem;
  readonly output: Output;
}

const cliSpec = {
  name: "moon-nix-update-vendor-hash",
  description:
    "Refresh the vendorHash of each Go tool in nix/cli-tools.json, or of the tools named as arguments",
} as const;

const toolsFile = join("nix", "cli-tools.json");

// Nix reports the hash of a module set only when the declared one is wrong, so
// each tool gets an empty hash, its module set is built, and the hash that the
// build got replaces it. A build that reports no hash restores the file.
export const main = (
  argv: readonly string[],
  startDirectory: string,
  dependencies: UpdateVendorHashDependencies,
): number => {
  const args = parseCliArgs(cliSpec, argv);
  if (args.kind === "help") {
    dependencies.output.stdout(args.text);
    return 0;
  }
  const {fs, output} = dependencies;
  const rootDir = findWorkspaceRoot(startDirectory, fs);
  const path = join(rootDir, toolsFile);
  const read = () => parseTools(fs.readText(path), toolsFile);
  for (const name of selectTools(read(), args.positionals)) {
    const before = read();
    fs.writeFile(path, renderTools(withVendorHash(before, name, "")));
    let vendorHash: string;
    try {
      vendorHash = vendorHashFromBuildLog(
        dependencies.buildGoModules(rootDir, name),
      );
    } catch (error) {
      fs.writeFile(path, renderTools(before));
      throw error;
    }
    fs.writeFile(path, renderTools(withVendorHash(before, name, vendorHash)));
    output.stdout(`${name}: ${vendorHash}`);
  }
  return 0;
};
