# Contributing

Install the workspace dependencies, change the package that owns the concern, and run its checks before creating a conventional commit. Submit version changes through the reviewed release workflow.

## Validate a change

Run package checks while editing, then run the repository gate before delivery. The root `flake.nix` provides every build tool in one development shell. direnv enters the shell through `.envrc` after `direnv allow`; without direnv, run a command through `nix develop`.

```bash
npm install
npx moon run <project>:ci-check --force
nix develop --no-update-lock-file --command npx moon run :ci-check --force
```

Integration and acceptance suites use separate task tags. Run the applicable suites for changes that affect process execution or external integration. A skipped or cached check is not new validation evidence.

## Structure

Find the rules for a package in the `AGENTS.md` of its group directory under `packages/`. A `CLAUDE.md` beside each `AGENTS.md` points at it. The tree below shows the group directories and what each holds.

```
packages/
  runtime/
    plugin/
      plugin-*/               # Installable groups of related skills
        skills/*/             # Skill instructions, references, scripts, and evals
  tooling/
    cli/                      # Agent command-line tools, platform binaries, and GitHub releases
    script/                   # Moon task binaries and shared script code
  sandbox/
    operator/                 # Kubernetes agent operator
    image/                    # Operator image build and publishing
  library/                    # Shared TypeScript and Go libraries
  config/                     # Shared configuration packages
  asset/                      # Private diagrams and images

```

## Development

Use [moonrepo](https://moonrepo.dev/) to run a package task, query projects, or run an aggregate task across the workspace.

```bash
npm install                         # Setup
npx moon run <project>:<task>       # Run task for specific project
npx moon run :<task>                # Run task for all projects
npx moon query projects             # List all projects
```

## Commit Convention

Write a [Conventional Commit](https://www.conventionalcommits.org/) that states the resulting behavior or the purpose of the change.

```
type(scope): description
```

### Types

Start the commit with the type that matches the change.

| Type       | Description        |
| ---------- | ------------------ |
| `feat`     | New feature        |
| `fix`      | Bug fix            |
| `docs`     | Documentation      |
| `style`    | Formatting         |
| `refactor` | Code restructuring |
| `test`     | Tests              |
| `chore`    | Maintenance        |
| `build`    | Build system       |
| `ci`       | CI configuration   |
| `perf`     | Performance        |
| `revert`   | Revert commit      |

## Version Bump and Release

Submit version changes through a reviewed `version packages` pull request. Merging that pull request to `main` runs the release workflow; do not publish or tag packages directly.

The repository has these release lines, each versioned in lockstep within itself: the grouped plugin packages, the `npm`-tagged `config` packages together with `shared-core`, and one line for each agent command-line tool with its platform binaries.

The versioning workflow:

1. Bumps the version in the target package's `package.json`
2. Updates all workspace packages that depend on it
3. Generates a `CHANGELOG.md` entry from the conventional commits since the last version change

The release workflow lists the packages and versions selected by Moon from the base Git ref. For a manual dry run, choose a ref before the intended release changes. An empty selection fails the workflow.

## Agent Skills

Each plugin in `packages/runtime/plugin/` owns related skills under `skills/` and holds no slash commands. Each skill keeps its harness-neutral `SKILL.md`, references, scripts, assets, and evaluations together. Skill Moon project identifiers are `skill-<name>`; plugin project identifiers are `plugin-<group>`.

Run `npx moon run script-moon-plugin-sync-installation:plugin-installation-sync` after changing plugin versions, names, dependencies, or harness support. It writes the marked installation section in each plugin README. Run `npx moon run script-moon-plugin-sync-installation:plugin-installation-check` to report READMEs whose installation section has drifted.

## Code Style

Write functional, modular code with direct imports, strict types and no unused code.

- **Paradigm**: Functional programming (see `packages/runtime/plugin/plugin-core/skills/applying-fp/SKILL.md`)
- **Imports**: Direct from source, no re-exports
- **Design**: Modular functions, explicit context, small focused files
- **Quality**: Strict types, clear naming, explicit error handling
- **Deprecation**: Remove unused code immediately
