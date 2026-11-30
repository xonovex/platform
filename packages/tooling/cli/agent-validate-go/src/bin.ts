#!/usr/bin/env node
import {launchTool} from "@xonovex/core/launcher";
import {createNodeRuntime} from "@xonovex/core/launcher-node";

process.exitCode = await launchTool(
  "@xonovex/agent-validate-go",
  createNodeRuntime(import.meta.url),
);
