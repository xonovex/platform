# Xonovex Platform Monorepo

Run coding agents locally with Agent Launch, follow the progress of a planned change with Agent Track, run policy-governed Kubernetes Jobs with the Agent Operator, or install grouped plugins for reusable skills.

![License](https://img.shields.io/badge/license-MIT-blue) ![Node](https://img.shields.io/badge/node-22.18%2B-green) ![Go](https://img.shields.io/badge/go-1.27%2B-00ADD8)

## Choose an entry point

Choose the component that matches the task. Skills provide instructions and supporting resources; installed guidance alone does not enforce a policy.

| Task | Start here |
| --- | --- |
| Run Claude Code, Codex, GitHub Copilot CLI, Kiro CLI, OpenCode or Pi locally | [Agent Launch](packages/tooling/cli/agent-launch-go/README.md) |
| Validate skills, plugins and instructions | [Agent Validate](packages/tooling/cli/agent-validate-go/README.md) |
| Follow a Workflow bundle in the terminal or the browser | [Agent Track](packages/tooling/cli/agent-track-go/README.md) |
| Audit the sources of skills and documents | [Agent Audit](packages/tooling/cli/agent-audit-go/README.md) |
| Measure skills and instructions with model evals | [Agent Eval](packages/tooling/cli/agent-eval-go/README.md) |
| Run agents as Kubernetes Jobs | [Agent Operator quick start](packages/sandbox/operator/agent-operator-go/docs/quick-start.md) |
| Install skills | [Plugin catalog](#agent-plugins) |
| Take a change from research to delivery | [Workflow guide and diagram](packages/runtime/plugin/plugin-workflow/README.md) |
| Change or release the repository | [Contributing guide](CONTRIBUTING.md) |

Agent Launch and the operator support Claude Code, Codex, GitHub Copilot CLI, Kiro CLI, OpenCode and Pi, model-provider routing, Git and Jujutsu workspaces, and Nix provisioning. Agent Launch offers bubblewrap, Docker, Docker Sandboxes and OpenShell isolation, and Seatbelt on macOS. The operator uses cluster-provided gVisor, Kata, and Confidential Containers runtime classes. Each component documents its requirements and guarantees.

## Quick Start

Install the component for your use case: Agent Launch, Agent Track, the validation, audit and eval tools, the Kubernetes operator, or the plugins.

### Agent Launch

Install the CLI, define a model provider in a file, and start a Claude Code run in a bubblewrap sandbox. The CLI ships no provider and no model id. The [provider reference](packages/tooling/cli/agent-launch-go/README.md#providers) holds example files to copy.

```bash
npm install -g @xonovex/agent-launch-go
agent-launch providers list
agent-launch run --agent claude --isolation bwrap --provider <name>
```

Select isolation, provisioning, and network behavior independently. Use `agent-launch run --dry-run` to inspect the resolved configuration. The [CLI reference](packages/tooling/cli/agent-launch-go/README.md#run) lists supported flags, and the [agent execution policy](packages/AGENTS.md#agent-execution-policy) defines the guarantees.

### Agent Track

Install Agent Track and the `xonovex-workflow` plugin, then follow a Workflow bundle, the `plans/<change>` directory that the workflow skills write: `status` prints the progress in the terminal, and `serve` shows a live view in the browser.

Agent Track checks each bundle against the file schemas in the plugin, and it never changes the bundle. Install the plugin with Agent Launch, even when your harness has it already: Agent Launch keeps its own plugin store, and `claude plugin install` does not fill it. `agent-launch plugin install` shows the digest of the plugin and asks you to approve it.

```bash
npm install -g @xonovex/agent-track-go @xonovex/agent-launch-go
agent-launch marketplace add https://github.com/xonovex/platform
agent-launch plugin install xonovex-workflow@xonovex-marketplace
agent-track status plans/<change>
agent-track serve plans/<change>
```

![agent-track status on the saved-searches example bundle: one work package with two work items, their readiness, their stage, the acceptance criteria that pass and the dependency between them](packages/asset/asset-images/agent-track-status.png)

![The overview page of agent-track serve on the saved-searches example bundle: the next action, the phases from research to close-out with their progress, and the phase list in the sidebar](packages/asset/asset-images/agent-track-overview.png)

To try it without a bundle of your own, run `agent-track serve packages/runtime/plugin/plugin-workflow/examples/saved-searches` in a clone of this repository. The screenshots show this example bundle.

The [Agent Track reference](packages/tooling/cli/agent-track-go/README.md) shows the work and flow pages and lists the options. The [workflow guide](packages/runtime/plugin/plugin-workflow/README.md) explains the bundle that Agent Track reads.

### Validation, Audit and Eval Tools

Install the commands that check the plugin catalog and your own skills. Each command is a separate npm package with a binary for each supported platform.

```bash
npm install -g @xonovex/agent-validate-go @xonovex/agent-audit-go @xonovex/agent-eval-go
agent-validate --strict
agent-audit sources packages/runtime/plugin
```

Or install them with Nix on Linux, or on macOS on arm64. The flake of this repository builds each command from source as the package `agent-validate`, `agent-audit`, `agent-eval`, `agent-launch` or `agent-track`:

```bash
nix profile install github:xonovex/platform#agent-validate github:xonovex/platform#agent-audit github:xonovex/platform#agent-eval
```

A flake that takes this repository as an input reads the same packages from `packages.<system>`.

`agent-eval` calls a model, so it runs only when you start it and spends the budget you pass.

### Agent Kubernetes Operator

Follow the [operator quick start](packages/sandbox/operator/agent-operator-go/docs/quick-start.md) to install the operator, create an execution policy, configure credentials, and submit an AgentRun. It requires cert-manager, a digest-pinned agent image, and a sandboxed RuntimeClass already available in the cluster.

### Agent Plugins

Install the grouped plugins your tasks need. Each plugin owns related skills and ships no slash commands.

| Plugin | Purpose |
| --- | --- |
| [`xonovex-agentic`](packages/runtime/plugin/plugin-agentic/README.md) | Configure coding-agent harnesses and author their skills, commands, and project instructions. |
| [`xonovex-core`](packages/runtime/plugin/plugin-core/README.md) | Apply software design, testing, review, version control, credentials, and accessibility practices. |
| [`xonovex-game-engine`](packages/runtime/plugin/plugin-game-engine/README.md) | Build game engines, renderers, audio systems, editors, asset pipelines, and multiplayer networking. |
| [`xonovex-integrations`](packages/runtime/plugin/plugin-integrations/README.md) | Use GitHub and GitLab for issues, pull requests, delivery, and continuous integration. |
| [`xonovex-languages`](packages/runtime/plugin/plugin-languages/README.md) | Write Python, shell, SQL, and Lua, including TypeScript compiled to Lua. |
| [`xonovex-native`](packages/runtime/plugin/plugin-native/README.md) | Write, build, and debug portable native C99 systems with explicit memory, concurrency, and data layouts. |
| [`xonovex-platform`](packages/runtime/plugin/plugin-platform/README.md) | Configure Moon tasks and build and operate Docker images, Kubernetes workloads, and Terraform infrastructure. |
| [`xonovex-typescript`](packages/runtime/plugin/plugin-typescript/README.md) | Develop the TypeScript stack, its frameworks, package tooling, validation, and tests. |
| [`xonovex-workflow`](packages/runtime/plugin/plugin-workflow/README.md) | Take a change from research to validated delivery in one directory of files that every step reads and writes. |
| [`xonovex-writing`](packages/runtime/plugin/plugin-writing/README.md) | Revise prose and write technical documents, articles, news, and travel guides. |

#### Claude Code

Add the marketplace, then install the plugins needed for the task:

```bash
claude plugin marketplace add xonovex/platform
claude plugin install xonovex-core@xonovex-marketplace
claude plugin install xonovex-workflow@xonovex-marketplace
claude plugin install xonovex-typescript@xonovex-marketplace
```

#### Codex

Add the marketplace, then install the plugins needed for the task:

```bash
codex plugin marketplace add xonovex/platform
codex plugin add xonovex-core@xonovex-marketplace
codex plugin add xonovex-workflow@xonovex-marketplace
codex plugin add xonovex-typescript@xonovex-marketplace
```

## Development

Run the repository tasks and gates with Moon. Another repository builds the documentation website from this content.

### Repository tasks

Install workspace dependencies before running Moon tasks and repository gates.

```bash
git clone https://github.com/xonovex/platform.git
cd platform && npm install
```

[Moon](https://moonrepo.dev/) manages project tasks. The [contributing guide](CONTRIBUTING.md) describes validation and release rules.

```bash
npx moon run <project>:<task>    # run a specific task
npx moon run :<task>             # run a single-colon task across matching projects
npm run fmt:check                # run the repository format-check aggregate
npx moon query projects          # list all projects
```

### Documentation website

The searchable documentation website of this repository is built by the package `packages/xonovex/xonovex-docs` of the `drodan-platform` repository from this repository's content at a recorded commit.

## License

The repository uses the MIT License.

See [CONTRIBUTING.md](CONTRIBUTING.md) for the complete development setup and contribution guidelines.
