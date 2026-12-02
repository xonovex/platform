#!/usr/bin/env node
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {processInput} from "@xonovex/script-moon-common/adapters/input-node";
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {main} from "./mirror-manifest.js";

process.exitCode = main(process.argv.slice(2), {
  fs: nodeFileSystem,
  input: processInput,
  output: processOutput,
});
