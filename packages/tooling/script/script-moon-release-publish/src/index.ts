#!/usr/bin/env node
import {processExecutableResolver} from "@xonovex/script-moon-common/adapters/executable-node";
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {
  queryMoonAffectedProjects,
  queryMoonProjects,
} from "@xonovex/script-moon-common/adapters/moon-query-node";
import {runMoonTargets} from "@xonovex/script-moon-common/adapters/moon-run-node";
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {errorLine} from "@xonovex/script-moon-common/logging";
import {main} from "./release-publish.js";

const resolveExecutable = processExecutableResolver(nodeFileSystem);

try {
  process.exitCode = main(process.argv.slice(2), process.cwd(), {
    listAffectedProjects: queryMoonAffectedProjects(resolveExecutable),
    listProjects: queryMoonProjects(resolveExecutable),
    runTargets: runMoonTargets(resolveExecutable),
    fs: nodeFileSystem,
    output: processOutput,
  });
} catch (error: unknown) {
  processOutput.stderr(
    errorLine(error instanceof Error ? error.message : String(error)),
  );
  process.exitCode = 1;
}
