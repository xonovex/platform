import {defineConfig} from "vitest/config";

export default defineConfig({
  test: {
    coverage: {
      // The moon adapter spawns moon in a workspace, and test/specs/integration
      // drives it.
      exclude: ["src/adapters/*-node.ts"],
    },
  },
});
