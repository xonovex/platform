#!/usr/bin/env node
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {nodeManifestStore} from "./adapters/manifest-store-node.js";
import {readStandardInput} from "./adapters/stdin-node.js";
import {main} from "./mirror-manifest.js";

process.exitCode = main(process.argv.slice(2), {
  store: nodeManifestStore(process.pid),
  readInput: readStandardInput,
  output: processOutput,
});
