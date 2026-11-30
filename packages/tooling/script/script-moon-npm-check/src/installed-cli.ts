import {join} from "node:path";
import type {FileSystem} from "@xonovex/script-moon-common/file-system";
import {readPkg} from "@xonovex/script-moon-common/package-json";

interface CliInstallPlan {
  readonly packageRoots: readonly string[];
  readonly command: string;
}

export type RunInstalledCli = (plan: CliInstallPlan) => string;

const readIdentity = (root: string, fs: FileSystem) => {
  const path = join(root, "package.json");
  const manifest = readPkg(path, fs);
  const {name, version} = manifest;
  if (!name || !version)
    throw new Error(`${path} must declare a name and a version`);
  return {...manifest, name, version};
};

export const checkInstalledCli = (
  launcherRoot: string,
  coreRoot: string,
  platform: string,
  fs: FileSystem,
  run: RunInstalledCli,
): string => {
  const launcher = readIdentity(launcherRoot, fs);
  const core = readIdentity(coreRoot, fs);
  if (launcher.dependencies?.[core.name] !== core.version) {
    throw new Error(
      `${launcher.name} must depend on ${core.name}@${core.version}`,
    );
  }

  const platformName = `${launcher.name}-${platform}`;
  const platformVersion = launcher.optionalDependencies?.[platformName];
  if (platformVersion !== launcher.version) {
    throw new Error(
      `${launcher.name} must declare ${platformName}@${launcher.version} as an optional dependency`,
    );
  }
  const platformRoot = `${launcherRoot}-${platform}`;
  const binary = readIdentity(platformRoot, fs);
  if (binary.name !== platformName || binary.version !== platformVersion) {
    throw new Error(
      `${platformRoot} must provide ${platformName}@${platformVersion}`,
    );
  }

  const command = launcher.name
    .slice(launcher.name.lastIndexOf("/") + 1)
    .replace(/-go$/, "");
  const expectedVersionOutput = `${command} version ${launcher.version}`;
  const output = run({
    packageRoots: [launcherRoot, coreRoot, platformRoot],
    command,
  }).trim();
  if (output !== expectedVersionOutput) {
    throw new Error(
      `Installed ${command} printed ${JSON.stringify(output)}. Expected ${JSON.stringify(expectedVersionOutput)}.`,
    );
  }
  return output;
};
