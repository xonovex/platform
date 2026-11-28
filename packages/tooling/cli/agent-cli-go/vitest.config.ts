import baseConfig from "@xonovex/vitest-config-node";
import {defineConfig, mergeConfig} from "vitest/config";

export default defineConfig(
  mergeConfig(baseConfig, {
    test: {
      coverage: {
        // bin.ts is the composition root: it holds the spawn, filesystem and
        // process adapters, which only the launched binary exercises.
        exclude: ["src/bin.ts"],
        thresholds: {
          "src/launcher.ts": {
            statements: 95,
            branches: 90,
            functions: 95,
            lines: 95,
          },
          // The core of the browser scripts is pure, so the unit tests reach
          // every line. The browser specifications prove the modules that
          // bind it to the page.
          "internal/workflow/html/assets/js/core/**": {
            statements: 100,
            branches: 100,
            functions: 100,
            lines: 100,
          },
        },
      },
    },
  }),
);
