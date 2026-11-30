import {spawn} from "node:child_process";
import {existsSync} from "node:fs";
import {createRequire} from "node:module";
import {arch, constants, platform} from "node:os";
import {dirname, join} from "node:path";
import type {LauncherRuntime} from "./launcher.js";

/**
 * Binds the launcher to this Node.js process. The platform packages are
 * dependencies of the launcher package and not of this one, so they resolve
 * from launcherUrl.
 */
export const createNodeRuntime = (launcherUrl: string): LauncherRuntime => {
  const require = createRequire(launcherUrl);
  return {
    currentPlatform: platform(),
    architecture: arch(),
    arguments: process.argv.slice(2),
    environment: process.env,
    signalNumber: (signal) => constants.signals[signal],
    locateBinary: (packageName, binaryName) => {
      try {
        const binaryPath = join(
          dirname(require.resolve(`${packageName}/package.json`)),
          "bin",
          binaryName,
        );
        return existsSync(binaryPath) ? binaryPath : undefined;
      } catch {
        return;
      }
    },
    runBinary: (binaryPath, arguments_, environment) =>
      new Promise((resolve) => {
        const child = spawn(binaryPath, arguments_, {
          stdio: "inherit",
          env: environment,
        });
        child.on("error", (error) => {
          resolve({kind: "failed-to-start", error});
        });
        child.on("close", (code, signal) => {
          resolve({kind: "closed", code, signal});
        });
      }),
    reportError: (message) => {
      console.error(message);
    },
  };
};
