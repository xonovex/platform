import {spawn} from "node:child_process";
import {existsSync} from "node:fs";
import {createRequire} from "node:module";
import {arch, constants, platform} from "node:os";
import {dirname, join} from "node:path";
import type {LauncherRuntime} from "./launcher.js";

const forwardedSignals = [
  "SIGHUP",
  "SIGINT",
  "SIGTERM",
] as const satisfies readonly NodeJS.Signals[];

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
        // Windows delivers console interrupts to the child directly and
        // cannot intercept process termination.
        const listeners = (platform() === "win32" ? [] : forwardedSignals).map(
          (signal) => {
            const forward = () => child.kill(signal);
            process.on(signal, forward);
            return {signal, forward};
          },
        );
        const stopForwarding = () => {
          for (const {signal, forward} of listeners) {
            process.off(signal, forward);
          }
        };
        child.once("error", (error) => {
          stopForwarding();
          resolve({kind: "failed-to-start", error});
        });
        child.once("close", (code, signal) => {
          stopForwarding();
          resolve({kind: "closed", code, signal});
        });
      }),
    reportError: (message) => {
      console.error(message);
    },
  };
};
