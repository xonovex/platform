import {execFileSync} from "node:child_process";
import {readFileSync} from "node:fs";
import {join} from "node:path";
import {selectReleaseTasks} from "./release-selection.mjs";

const queryMoon = (args, env = process.env) =>
  JSON.parse(
    execFileSync("npx", ["moon", "query", ...args], {
      encoding: "utf8",
      env,
      maxBuffer: 16 * 1024 * 1024,
      stdio: ["ignore", "pipe", "inherit"],
    }),
  );

try {
  const [base, mode] = process.argv.slice(2);
  if (!base || !["publish", "dry-run"].includes(mode)) {
    throw new Error(
      "usage: node .moon/scripts/release.mjs <base> <publish|dry-run>",
    );
  }
  const task = mode === "publish" ? "ci-publish" : "ci-publish-dry-run";
  const {tasks} = queryMoon(
    ["tasks", "--id", "ci-publish", "--affected=remote"],
    {
      ...process.env,
      MOON_BASE: base,
      MOON_HEAD: "HEAD",
    },
  );
  const {projects} = queryMoon(["projects"]);
  const selection = selectReleaseTasks(
    task,
    base,
    tasks,
    projects.map(({id, source, config}) => ({
      id,
      source,
      tags: config.tags ?? [],
    })),
  );

  console.log(`Release targets changed since ${base}:`);
  for (const {target, packageRoot} of selection) {
    const manifest = join(packageRoot, "package.json");
    const {name, version} = JSON.parse(readFileSync(manifest, "utf8"));
    if (
      typeof name !== "string" ||
      !name ||
      typeof version !== "string" ||
      !version
    ) {
      throw new Error(`${manifest} must declare a name and a version`);
    }
    console.log(`  ${target} (${name}@${version})`);
  }
  execFileSync(
    "npx",
    [
      "moon",
      "run",
      "--color",
      "--concurrency",
      "1",
      "--base",
      base,
      "--head",
      "HEAD",
      ...selection.map(({target}) => target),
    ],
    {stdio: "inherit"},
  );
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
