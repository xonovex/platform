# moon-release-publish

Publishes every release project whose `ci-publish` task changed since a base commit: the npm packages and the GitHub releases of the Go tools. The CI release workflow runs it. It prints each target with the `name@version` of the package it releases, then runs the targets one at a time.

## Usage

```bash
npx moon run script-moon-release-publish:build
npx moon-release-publish --base HEAD~1 --dry-run
```

With `--dry-run`, it runs `ci-publish-dry-run` on the same projects instead of `ci-publish`.
