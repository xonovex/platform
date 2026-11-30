/** The platforms every tool ships a binary package for. */
const PLATFORMS: ReadonlySet<string> = new Set([
  "darwin-arm64",
  "darwin-x64",
  "linux-arm64",
  "linux-x64",
  "win32-x64",
]);

/**
 * Names the binary package of a tool for one platform: the launcher package
 * with the platform appended.
 */
export const getPlatformPackage = (
  launcherPackage: string,
  platform: NodeJS.Platform,
  architecture: string,
): string | undefined =>
  PLATFORMS.has(`${platform}-${architecture}`)
    ? `${launcherPackage}-${platform}-${architecture}`
    : undefined;

/** Names the binary: the launcher package without its scope. */
export const getBinaryName = (
  launcherPackage: string,
  platform: NodeJS.Platform,
): string => {
  const name = launcherPackage.slice(launcherPackage.indexOf("/") + 1);
  return platform === "win32" ? `${name}.exe` : name;
};

/**
 * Finds an installed binary. The adapter owns the package layout: it returns
 * the path of the named binary inside the named package, or undefined when
 * either is missing.
 */
interface BinaryLookup {
  readonly locateBinary: (
    packageName: string,
    binaryName: string,
  ) => string | undefined;
}

type BinaryResolution =
  | {readonly ok: true; readonly binaryPath: string}
  | {readonly ok: false; readonly error: string};

/** How a child process ended: it failed to start, or it closed. */
type ChildOutcome =
  | {readonly kind: "failed-to-start"; readonly error: Error}
  | {
      readonly kind: "closed";
      readonly code: number | null;
      readonly signal: NodeJS.Signals | null;
    };

export interface LauncherRuntime extends BinaryLookup {
  readonly currentPlatform: NodeJS.Platform;
  readonly architecture: string;
  readonly arguments: readonly string[];
  readonly environment: NodeJS.ProcessEnv;
  readonly signalNumber: (signal: NodeJS.Signals) => number;
  readonly runBinary: (
    binaryPath: string,
    arguments_: readonly string[],
    environment: NodeJS.ProcessEnv,
  ) => Promise<ChildOutcome>;
  readonly reportError: (message: string) => void;
}

export const findBinary = (
  launcherPackage: string,
  currentPlatform: NodeJS.Platform,
  architecture: string,
  lookup: BinaryLookup,
): BinaryResolution => {
  const packageName = getPlatformPackage(
    launcherPackage,
    currentPlatform,
    architecture,
  );
  if (packageName === undefined) {
    return {
      ok: false,
      error: `No binary available for ${currentPlatform}-${architecture}`,
    };
  }

  const binaryPath = lookup.locateBinary(
    packageName,
    getBinaryName(launcherPackage, currentPlatform),
  );
  return binaryPath === undefined
    ? {
        ok: false,
        error: `Binary not found. Install with: npm install -g ${launcherPackage}`,
      }
    : {ok: true, binaryPath};
};

export const childExitCode = (
  code: number | null,
  signal: NodeJS.Signals | null,
  signalNumber: (signal: NodeJS.Signals) => number,
): number => {
  if (code !== null) return code;
  if (signal === null) return 1;
  return 128 + signalNumber(signal);
};

/**
 * Runs the platform binary of the tool that launcherPackage publishes and returns the exit code the launcher process
 * must end with.
 */
export const launchTool = async (
  launcherPackage: string,
  runtime: LauncherRuntime,
): Promise<number> => {
  const resolution = findBinary(
    launcherPackage,
    runtime.currentPlatform,
    runtime.architecture,
    runtime,
  );
  if (!resolution.ok) {
    runtime.reportError(resolution.error);
    return 1;
  }

  const outcome = await runtime.runBinary(
    resolution.binaryPath,
    runtime.arguments,
    runtime.environment,
  );
  if (outcome.kind === "failed-to-start") {
    runtime.reportError(`Failed to start: ${outcome.error.message}`);
    return 1;
  }
  return childExitCode(outcome.code, outcome.signal, runtime.signalNumber);
};
