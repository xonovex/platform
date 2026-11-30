/// <reference types="vitest" />

import baseConfig from "@xonovex/vitest-config-node";
import {defineConfig, mergeConfig} from "vitest/config";

export default defineConfig(
  mergeConfig(baseConfig, {
    test: {
      coverage: {
        // launcher-node.ts holds the spawn, filesystem and process adapters,
        // which only a launched binary exercises.
        exclude: ["src/launcher-node.ts"],
      },
    },
  }),
);
