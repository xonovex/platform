import assert from "node:assert/strict";
import {test} from "node:test";
import {selectReleaseTasks} from "../../../release-selection.mjs";

const projects = [
  {id: "cli", source: "packages/cli", tags: ["cli"]},
  {
    id: "cli-github",
    source: "packages/cli-github",
    tags: ["github-release"],
  },
  {id: "other", source: "packages/other", tags: ["npm"]},
];

test("the dry run checks the selected publish projects and their released packages", () => {
  assert.deepEqual(
    selectReleaseTasks(
      "ci-publish-dry-run",
      "base",
      {"cli-github": {}, cli: {}},
      projects,
    ),
    [
      {target: "cli:ci-publish-dry-run", packageRoot: "packages/cli"},
      {target: "cli-github:ci-publish-dry-run", packageRoot: "packages/cli"},
    ],
  );
});

test("an empty publish selection fails and names its base", () => {
  assert.throws(
    () => selectReleaseTasks("ci-publish-dry-run", "HEAD~1", {}, projects),
    /No ci-publish-dry-run targets changed since HEAD~1/,
  );
});
