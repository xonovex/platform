# moon-version-bump

Use this command to move one package or a lockstep release line to a new version. It updates affected workspace dependencies and generates changelog entries from Git history.

## Usage

Preview a version change with `--dry-run` before the command writes files.

```bash
npx moon-version-bump              # patch bump (default)
npx moon-version-bump minor        # minor bump
npx moon-version-bump --type major # major bump
npx moon-version-bump --dry-run    # preview without writing
npx moon-version-bump --exact 2.0.0          # set exact version
npx moon-version-bump --preid beta           # prerelease: 1.2.4-beta.0
npx moon-version-bump --no-changelog         # skip changelog generation
npx moon-version-bump --no-dependents        # skip updating dependents
npx moon-version-bump --changelog-path CHANGES.md  # custom changelog file
npx moon-version-bump --git-base abc1234     # override git base ref
npx moon-version-bump --include-types feat,fix,chore  # custom included types
npx moon-version-bump --lockstep a,b,c --type minor   # move a release line as one
```

## Options

Use these options to select the version, affected packages, and changelog behavior.

| Flag | Type | Description |
| --- | --- | --- |
| `--type, -t` | string | Bump type: patch, minor, or major (default: patch) |
| `--dry-run, -d` | boolean | Preview changes without writing files |
| `--no-changelog` | boolean | Skip changelog generation |
| `--no-dependents` | boolean | Skip updating dependent packages |
| `--changelog-path <path>` | string | Custom changelog filename (default: `CHANGELOG.md`) |
| `--preid <tag>` | string | Prerelease identifier (for example, `beta` produces `1.2.4-beta.0`) |
| `--exact <version>` | string | Set exact version instead of bumping |
| `--git-base <ref>` | string | Override git ref for changelog commit range |
| `--include-types <types>` | string | Comma-separated conventional commit types to include (default: `feat,fix,refactor,perf,docs`) |
| `--lockstep <packages>` | string | Comma-separated packages to move to one shared version in a single write |

## Behavior

For a single package, the command bumps the version, updates the workspace dependents and generates a changelog entry, in this order. `--no-dependents` skips the second step, and `--no-changelog` skips the third:

1. Bumps the version in `package.json`
2. Updates all workspace packages that depend on this package by the lockstep dependent rule below, as a lockstep set of one at the new version: references move, each released dependent is patch-bumped with its whole [release line](#release-lines), and the moves propagate
3. Generates a `CHANGELOG.md` entry from conventional commits since the last version change, and marks each commit whose type carries the `!` breaking-change marker with a `**Breaking:**` prefix
4. Skips changelog generation when the version was already bumped (idempotency)

## Lockstep mode

Use `--lockstep` to move a complete release line to one version in a single transaction. A set that names only part of a release line is rejected before anything is written, with the packages to add. The command plans every version and exact `@xonovex/*` reference in memory before it writes. It does not expose an intermediate state in which a reference and version disagree. This transaction supports dependency cycles such as the cycle between `eslint-config-base` and `prettier-config`, for which no valid per-package update order exists.

```bash
npx moon run workspace-config:version-bump-lockstep -- \
  --lockstep eslint-config-base,prettier-config,ts-config-base --type minor --dry-run
```

A member is named by its package name (`@xonovex/prettier-config`) or by its project directory (`prettier-config`). The run works from any directory inside the workspace; the moon task above runs it from the workspace root. The per-project `<project>:version-bump` task bumps one package; a release line goes through the workspace task instead of a loop over that task. Run it with `--dry-run` first: the preview names every member, every reference that moves, and every dependent the run patch-bumps; a dependent the run does not bump shows `(version unchanged)`.

Semantics:

- The target version is derived from the highest committed version among the members, so a member a peer already patch-bumped in the worktree is lifted to the shared version instead of dragging the line down.
- Every member is written at the target version, and every exact reference to a member is rewritten, including `optionalDependencies` such as the platform packages of `agent-launch-go`.
- A package outside the set that holds a reference to a member has that reference rewritten too, in the same transaction. It is patch-bumped once for the whole set, together with every other package of its [release line](#release-lines), when it is public, not already bumped in the worktree, and its line was [released](#released-dependents). It is left at its version when it is private, already bumped, or its line was never released. Each package of a moved line gains its changelog section. Propagation runs to a fixed point: a patch-bumped dependent is itself held by exact references elsewhere, so those move as well and their holders follow the same rule, until nothing changes. A dependent that keeps its version ends the chain.
- A member always moves to the target version, whether it was released or not, and so does every reference that one member holds to another.
- Each member whose version actually moves gains a `## <version>` changelog section built from the conventional commits since its previous release, followed by the `Updated dependency ... to X` bullets for every internal reference that differs from `HEAD`. Re-running the same lockstep is a no-op and does not stack a second section.

## Release lines

Two public packages share a release line when one pins the other exactly in `optionalDependencies` and both hold that version. A line is every package reached through that relation, such as a launcher and its five platform packages. A private release package such as `agent-launch-go-github` pins the platform packages at a different version, so it is not part of the line: it is a dependent whose references move while its version stays.

## Released dependents

A dependent is patch-bumped only when Git records a release of a package of its release line. The check reads only the local repository, so fetch the tags before a release run. A line that was never released keeps its version and ships the rewritten reference in its first release. This keeps a launcher that was never released in step with its platform packages. Git records a release in one of two ways:

- **Version history**: a committed `package.json` of the package holds a version other than its committed version. A version moves only through a version bump, which ships as a release.
- **Release tag**: a tag `<project directory>-v<version>` exists, such as `agent-launch-go-v0.3.0`. A GitHub release writes this tag, which also records a first release that kept its initial version.

A package with neither record counts as never released.
