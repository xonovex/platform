import {defineConfig} from "vitest/config";

export default defineConfig({
  test: {
    coverage: {
      // The node adapters reach a real disk and stdin, and test/specs/integration
      // drives it.
      exclude: ["src/adapters/*-node.ts"],
    },
  },
});
