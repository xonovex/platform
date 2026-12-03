# @xonovex/agent-track-go

Use `agent-track` to follow a Workflow bundle, the `plans/<change>` directory that the workflow skills write: `status` prints how far the work has come, and `serve` shows a live view in the browser. The tool only reads: the skills stay the only writers of a bundle.

![The overview page of agent-track serve on the saved-searches example bundle: the next action, the phases from research to close-out with their progress, and the phase list in the sidebar](../../../asset/asset-images/agent-track-overview.png)

The screenshots on this page show the [saved-searches example bundle](../../../runtime/plugin/plugin-workflow/examples/saved-searches/plan.md) of the `xonovex-workflow` plugin. To open it, run `agent-track serve packages/runtime/plugin/plugin-workflow/examples/saved-searches` in a clone of this repository.

## Installation

Install the command and the `xonovex-workflow` plugin: `status` and `serve` read their schemas from the plugin and fail without it.

Install the command globally from npm. The package selects the binary for the platform; the supported platforms are Linux and macOS on x64 and arm64, and Windows on x64.

```bash
npm install -g @xonovex/agent-track-go
```

Or install it with Nix on Linux, or on macOS on arm64. The flake of this repository builds it from source:

```bash
nix profile install github:xonovex/platform#agent-track
```

Then install the `xonovex-workflow` plugin with [Agent Launch](../agent-launch-go/README.md#plugin), even when your harness has it already: Agent Launch keeps its own plugin store, and `claude plugin install` does not fill it. `agent-launch plugin install` shows the digest of the plugin and asks you to approve it. To read the schemas from a checkout instead, see [Schema options](#schema-options).

```bash
npm install -g @xonovex/agent-launch-go
agent-launch marketplace add https://github.com/xonovex/platform
agent-launch plugin install xonovex-workflow@xonovex-marketplace
```

## Commands

Each command takes one bundle, or a family directory that holds `roadmap.md`, and reads it together with the findings of that roadmap against its member bundles.

| Command | Does |
| --- | --- |
| `agent-track status <bundle>` | Prints the work packages, what can start and how far each work item has come |
| `agent-track serve <bundle>` | Serves a live, read-only view to a browser on this machine |
| `agent-track completion <shell>` | Prints a shell completion script |

### Schema options

Both `status` and `serve` check a bundle against the Workflow schemas. The schemas come from the skills of the installed `xonovex-workflow` plugin, read from the plugin store that `agent-launch plugin install` fills and checked against the digest in its lock.

| Option | Effect |
| --- | --- |
| `--plugin <name>` | Reads the schemas of another installed plugin |
| `--store <dir>` | Reads another plugin store, `$XDG_DATA_HOME/agentic/plugins` by default |
| `--skills <dir>` | Reads the schemas from the `skills/` directory of a checkout instead |
| `--schemas <dir>` | Adds a directory whose schemas win on a shared schema name; repeatable |

### status

`agent-track status` prints the findings of a bundle. When no finding fails, it also prints the work packages, what can start and how far each work item has come.

```
agent-track status <bundle> [--json] [--skills <dir>] [--schemas <dir>] [--plugin <name>] [--store <dir>]
```

- The command checks each bundle with the rules of the `plan-bundle.py validate` script of the `recording-handoff` skill, except the check that the generated `index.md` and `log.md` files are current. It prints the findings, then each work package with its work items in `depends_on` order: the readiness, the stage (`defined`, `implemented`, `failing`, `validated` or `delivery-prepared`), the acceptance criteria that the latest verdict passes, the failed or blocked criteria that a settled decision accepts (`accepted c2` in the text, an `accepted` list in the JSON), the dependencies, and the decisions that a waiting item waits on. The work items that have no package come last.
- A bundle with a finding that fails shows its findings and no work, and the command exits 1.

![agent-track status on the saved-searches example bundle: one work package with two work items, their readiness, their stage, the acceptance criteria that pass and the dependency between them](../../../asset/asset-images/agent-track-status.png)

### serve

`agent-track serve` serves a live, read-only view of a bundle to a browser on this machine.

```
agent-track serve <bundle> [--skills <dir>] [--schemas <dir>] [--plugin <name>] [--store <dir>]
```

- The command serves the view on a free port of `127.0.0.1`, prints the URL to open, and runs until it is interrupted.
- The URL carries a one-time token. The first request with the token sets a session cookie of this server alone, and every other request needs the cookie.
- An open page updates when a file of the bundle changes.

The work page counts the work items by state and by step, and draws the dependency graph of each work package.

![The work page of agent-track serve: the work items by state and by step, and the work package with its dependency graph](../../../asset/asset-images/agent-track-work.png)

The flow page draws every current document of the bundle in its phase, from the research to the follow-up seeds, with the links between them.

![The flow page of agent-track serve: the documents of the saved-searches bundle in ten phases, with the links between them and the state of each document](../../../asset/asset-images/agent-track-flow.png)

## Testing

Run the unit tests for local logic, the integration tests for the real binary, and, on Linux only, the end-to-end tests for the pages in a headless browser.

```bash
npx moon run agent-track-go:ci-check         # unit tests, architecture tests, coverage floors, lint
npx moon run agent-track-go:ci-integration   # the real binary, git and file watching
npx moon run agent-track-go:ci-e2e           # the pages in headless Chromium, on Linux only
```

After a change to the pages or the output, capture the screenshots of the documentation again with `npx moon run agent-track-go:screenshot-build`, on Linux only. The [capture command](../../script/script-moon-agent-track-capture-screenshots/README.md) describes what each image shows.

## License

MIT
