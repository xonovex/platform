# Moon Task Scripts

Ship one Moon task binary per TypeScript script package, keep the shell scripts of one concern in a shell package, and share infrastructure through the script common packages.

- One TypeScript package ships one binary, named `moon-<domain>-<action>-<subject>`, or `moon-<domain>-<subject>` when its subcommands are the actions on one subject. A package that ships none is shared code: `script-moon-common` for anything cross-cutting.
- A capability that is not specific to one binary, such as a port, its adapters or a Moon query, lives in `script-moon-common`, and a binary package holds only its own rules and its composition.
- A shell package holds the shell scripts of one concern, has the tag `shell` and no `package.json`, and a task runs a script by its path from `$workspaceRoot` and lists that path in its `inputs`. A script with logic worth unit tests is TypeScript.
- No script package may depend on `shared-core`. `shared-core` is tagged `npm`, so its `npm-check`, publish, and version tasks depend on the script packages, and the reverse edge makes moon reject the project graph with `would_cycle`. Duplicate the few helpers a script needs into `script-moon-common` instead.
- Pass each binary's `main` its working directory and its ports, such as `script-moon-common`'s `FileSystem` and `Output`, with no default: `index.ts` is the only file that reads `process` and composes the node adapters, a unit spec drives the memory adapters, and only the integration tier reaches a real disk.
- Run these tools through `npx moon run <project>:<task>`, never `npx <bin>` directly. Each task declares a `~:build` dependency that refreshes `dist/`; `dist/` is gitignored and a moon task output, so invoking the linked bin directly executes whatever build happens to be on disk.
- Pass ad-hoc flags after `--`, for example `npx moon run skill-hono:skill-eval-triggers -- --split validation --runs 3`.
- Use `script:` for anything needing shell features (`case`, pipes, chaining); `command:` arrays are for simple executables and mangle multi-line arguments.
