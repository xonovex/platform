#!/usr/bin/env node
import {processExecutableResolver} from "@xonovex/script-moon-common/adapters/executable-node";
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {errorLine} from "@xonovex/script-moon-common/logging";
import {runInstalledCli} from "./adapters/install-cli-npm.js";
import {npmPackLister} from "./adapters/pack-lister-npm.js";
import {main} from "./npm-check.js";

const resolveExecutable = processExecutableResolver(nodeFileSystem);

try {
  process.exitCode = main(process.argv.slice(2), process.cwd(), {
    fs: nodeFileSystem,
    listPackedFiles: npmPackLister(resolveExecutable),
    installedCli: {
      platform: `${process.platform}-${process.arch}`,
      run: runInstalledCli(
        resolveExecutable,
        process.execPath,
        process.env.npm_execpath,
      ),
    },
    output: processOutput,
  });
} catch (error: unknown) {
  processOutput.stderr(
    errorLine(error instanceof Error ? error.message : String(error)),
  );
  process.exitCode = 1;
}
