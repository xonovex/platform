import {defineConfig} from "vitest/config";

export default defineConfig({
  test: {
    coverage: {
      // The nix build adapter spawns a process, and test/specs/integration
      // drives it.
      exclude: ["src/adapters/*-node.ts"],
    },
  },
});
