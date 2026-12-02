#!/usr/bin/env node
import {processExecutableResolver} from "@xonovex/script-moon-common/adapters/executable-node";
import {nodeFileSystem} from "@xonovex/script-moon-common/adapters/file-system-node";
import {processOutput} from "@xonovex/script-moon-common/adapters/output-node";
import {errorLine} from "@xonovex/script-moon-common/logging";
import {
  moonAffectedTasksQuery,
  moonProjectsQuery,
  moonTargetsRun,
} from "./adapters/moon-node.js";
import {main} from "./release-publish.js";

const resolveExecutable = processExecutableResolver(nodeFileSystem);

try {
  process.exitCode = main(process.argv.slice(2), process.cwd(), {
    queryAffectedTasks: moonAffectedTasksQuery(resolveExecutable, process.env),
    queryProjects: moonProjectsQuery(resolveExecutable, process.env),
    runTargets: moonTargetsRun(resolveExecutable),
    fs: nodeFileSystem,
    output: processOutput,
  });
} catch (error: unknown) {
  processOutput.stderr(
    errorLine(error instanceof Error ? error.message : String(error)),
  );
  process.exitCode = 1;
}
