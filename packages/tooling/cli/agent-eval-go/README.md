# Agent Eval Go

Use this CLI to measure whether skills load when they should, whether they improve answers, whether an instruction rule changes what an agent does, and how a flow of agents performs, and to convert the legacy eval files of skills into eval documents.

## Installation

Install the command globally from npm. The package selects the binary for the platform; the supported platforms are Linux and macOS on x64 and arm64, and Windows on x64.

```bash
npm install -g @xonovex/agent-eval-go
```

Or install it with Nix on Linux, or on macOS on arm64. The flake of this repository builds it from source:

```bash
nix profile install github:xonovex/platform#agent-eval
```

## Commands

Each eval protocol of `agent-eval` has its own command, and the other commands manage baselines, cost history, legacy eval files, the configuration and shell completion.

| Command | Measures |
| --- | --- |
| `agent-eval trigger <skill>` | Whether the skill loads for the queries that should load it, and not for the others |
| `agent-eval routing [plugin]` | Whether the model picks the right skill when several are on offer |
| `agent-eval output <skill>` | Whether the answers with the skill beat the answers without it, by tier; with `--with-skill-only`, the trials of the arm with the skill for a baseline |
| `agent-eval instruction <eval.json>` | Whether a rule of an instruction file changes behavior, by comparing present, absent and ablated runs |
| `agent-eval orchestration <flow.json>` | Whether a flow of agents, each running one step, meets its predicates within its budget |
| `agent-eval baseline record\|compare <results.json>...` | Records the trials of the arm under test, and fails a later run whose pooled pass rate may have dropped by the tolerance or more |
| `agent-eval cost` | Sums the cost history and saved checkpoints, counting each run once. Use `--file DIR/cost-history.json` for a custom results directory, or pass a differently named history file to read it on its own |
| `agent-eval migrate <path>...` | Converts `evals.json` and `eval-queries.json` into `eval-output.json` and `eval-trigger.json` |
| `agent-eval config show [--sources]` | Prints the merged eval section, and with `--sources` the layer and the file of each value |
| `agent-eval completion <shell>` | Prints a shell completion script |

### Run options

Use these options to select the project, the profile, the harness and the models of a run, and to set its budgets and its sandbox.

| Option | Effect |
| --- | --- |
| `--project FILE` | Project `agentic.json`, by default the nearest one from the working directory up to the repository root |
| `--approve-config-digest DIGEST` | Approves a project file with this digest: the eval section of the project `agentic.json`, or a harness override in `harnesses.d` beside it |
| `--profile NAME` | Profile of the eval section |
| `--harness claude\|codex` | Agent harness, from `SKILL_EVAL_HARNESS` or the profile by default |
| `--model`, `--judge-model` | Models that answer and that grade. An output document's `judge.model` takes precedence over `--judge-model`. The environment variables are `CLAUDE_MODEL` and `JUDGE_MODEL` for Claude or `CODEX_MODEL` and `CODEX_JUDGE_MODEL` for Codex. If no setting supplies a model, the harness selects it and the report and results say `harness default` |
| `--runs N` | Runs per query or arm, at most 3 |
| `--with-skill-only` | `output` only: runs the arm with the skill and starts no run without it. The run reports `MEASURED`, exits 0 when it completes, and gives no tier verdict, because the lift and the win rate need the other arm. It reports the passed assertion runs and the runs that loaded the skill, for `baseline record` and `baseline compare`. `protocols.output.withSkillOnly` in the eval section sets it |
| `--concurrency N` | Parallel model runs, at most 2 |
| `--max-model-runs N`, `--max-cost-usd USD` | Budget of one invocation, including retries. The eval section sets the default, with a fallback of 24 attempts and 2 US dollars. Spend uses reported usage and harness support for per-attempt caps |
| `--run-budget-usd USD` | Spend one trigger, generation or agent run may reach, at most 1 US dollar; by default 0.05 for a trigger run, 0.10 for a generation run and 0.25 for an agent run. The judge keeps 0.10 |
| `--batch-size N` | Most units to run in one invocation |
| `--resume` | Uses the latest run with the same inputs, including the effective timeout, sandbox and harness settings for generation and judging, and processes its remaining cases |
| `--dry-run` | Plans the work and runs no model |
| `--plugin-dir DIR` | Plugin package, or directory of plugins, to search for skills (repeatable) |
| `--results-dir DIR` | Checkpoints and cost history, `.agent-eval/results` by default |
| `--format text\|json` | Output format |
| `--sandbox none\|bwrap\|docker\|seatbelt` | Isolation of every harness run, `none` by default |
| `--sandbox-provision`, `--sandbox-network`, `--sandbox-image`, `--sandbox-runtime`, `--sandbox-nix-rev`, `--sandbox-passthrough` | The other settings of the sandbox; each replaces the value of the files |
| `--sandbox-init-command`, `--sandbox-nix-package`, `--sandbox-allow-host`, `--sandbox-credential`, `--sandbox-env` | Items the sandbox adds to the lists of the files (repeatable) |
| `--sandbox-require pinned-provision\|host-tools-unreachable\|egress-restricted\|kernel-isolation` | Guarantee the sandbox must give, or the run stops (repeatable) |

The exit status is 0 on a pass or on a complete run with `--with-skill-only`, 1 on a fail, 2 when the input is invalid or an infrastructure fault voided the run, and 3 when a budget stop or interruption leaves work to resume. On SIGINT or SIGTERM, the runner saves completed cases and reported usage before exiting.

Checkpoints from older versions remain readable. Start a fresh output, instruction or orchestration run to establish a checkpoint with the current inputs digest. To compare new results with a baseline for one of these protocols, record the baseline from runs with the current digest.

### Baselines

`agent-eval baseline record <results.json>...` writes the trials of the arm under test of one or more complete runs to `.agent-eval/baseline.json`, or to `--file`. `agent-eval baseline compare <results.json>...` compares one or more complete runs with it and exits 1 on a regression. The files on each side must share the protocol, profile and inputs digest and have distinct run IDs. Each case result records its trials: a trigger or routing case counts each query run, and a run passes when it did what the query expects; an output, instruction or orchestration case counts each predicate of each run. A case that offers the skill also records how many runs loaded it. The arm under test is every case of a protocol without arms, and the arm with the skill or the rule otherwise; the arm without the skill never reads the skill text, so neither command counts it.

The comparison pools the trials of every case in both the baseline and the run. With p1 the pooled pass rate of the run and p0 that of the baseline, it takes the one-sided 95 percent lower bound of p1 - p0 from the Newcombe hybrid score interval (Newcombe 1998, method 10) with Wilson intervals at z = 1.6448536. The run regresses when that bound is at or below minus the tolerance of the baseline (`--tolerance` of `record`, 0.1 by default), when a baseline case is missing from the run, or when the two share no trial. A case of the run that the baseline lacks is listed and not pooled. The report shows the pooled counts of both sides, the difference, the bound, the tolerance, the share of runs that loaded the skill, the cases whose pass rate changed, and the missing and added cases; the per-case changes inform and do not decide.

A small sample cannot show that a run is not worse: with every trial passed on both sides, the bound is -z²/(n + z²), so it stays above -0.1 only from 25 trials a side. The runs cap is 3. To pool several invocations, run each one with the same settings and omit `--resume` to create a separate results file. Pass every results file to `record` or `compare`. Record baselines again if they lack trial counts.

## Configuration

The `eval` section of `agentic.json` holds the plugin directories, the profiles, the protocol settings, the budgets and the sandbox. The eval section of a project file takes effect only after the user approves the digest of the file: at the terminal prompt, or with `--approve-config-digest`. Without an approval the run stops with exit status 2. `shared-config-go` merges the managed, user and project files with the budget and sandbox flags. A relative plugin directory resolves against the directory of the file that set it.

```json
{
  "$schema": "https://schemas.xonovex.com/agent/agentic.schema.json",
  "version": 1,
  "eval": {
    "pluginDirs": ["packages/runtime/plugin"],
    "defaultProfile": "ci",
    "profiles": { "ci": { "harness": "claude", "model": "claude-sonnet" } },
    "budgets": { "maxModelRuns": 12, "maxCostUsd": 1 }
  }
}
```

The approval is kept in `$XDG_STATE_HOME/agentic/trust.json`, and a changed file needs a new approval. The budgets are caps: a user or managed file sets them, a project file may only lower them, and a flag may raise them up to the managed cap.

The program, the flags and the file layout of each harness come from the harness facts of `shared-agent-go`. A file `harnesses.d/<harness>.json` beside the `agentic.json` of a layer overrides the facts it names, and the schema `https://schemas.xonovex.com/agent/harness-override.schema.json` checks it. The user file applies first, then the project file, then the managed file. A project override can change the program a run starts, so it takes effect only after the user approves its own digest, like the eval section.

### Sandbox

The `sandbox` member of the eval section, or the `--sandbox` flags, runs every harness process inside the isolator of agent-launch. By default the harness runs on the host, as it runs without agent-eval. The sandbox has the axes and the guarantees of the run section of agent-launch: `isolation` (`none`, `bwrap`, `docker` or `seatbelt`), `provision` (`none`, `nix` or `command`), `network` (`host`, `none` or `managed`) and the four `require*` guarantees. A sandbox that cannot give a guarantee stops the run with exit status 2. Only a user or managed file, or a flag, chooses the sandbox and what it may reach; a project file may only demand a guarantee. `docker-sandboxes` and `openshell` keep a sandbox alive apart from one command, so agent-eval does not offer them.

A docker sandbox always needs an image: set `eval.sandbox.image` in a user or managed `agentic.json`, or pass `--sandbox-image`. A docker sandbox without an image stops the run with exit status 2 before a container starts.

```json
{
  "version": 1,
  "eval": {
    "sandbox": {
      "isolation": "docker",
      "image": "registry.example/agent-eval-claude@sha256:...",
      "network": "none"
    }
  }
}
```

The sandbox binds only the private workspace of the run, read-write, and gets no terminal. The harness program must come from the sandbox, and the image is user data: agent-eval names no image. The image holds the harness program in `/usr/local/bin`, `/usr/bin` or `/bin`, or a `nix` provision with a pinned `nixRev` mounts the closure of the harness package into it. A docker run starts with `--rm` and the name `agent-eval-<hash of the workspace>`, and when a timeout or a stopped run ends the docker client first, agent-eval removes the container with `docker rm --force`. A container that cannot be removed is an infrastructure fault.

## Layout

Start at `cmd/agent-eval`, the composition root. `internal/registry` is the one file that names the concrete harnesses, protocols, predicates and confinements, and each eval protocol has its own package under `internal/protocol`.

| Package | Concern |
| --- | --- |
| `cmd/agent-eval` | Composition root |
| `internal/cmd` | Command tree, the driving adapter |
| `internal/registry` | The one file that names the concrete harnesses, protocols, predicates and confinements, and the isolators of agent-launch |
| `internal/run` | Drives the units of a plan under a budget, with checkpoints and resume |
| `internal/protocol/{trigger,routing,output,instruction,orchestration}` | One eval protocol each |
| `internal/harness`, `internal/harness/{claude,codex}` | Harness port and its leaves |
| `internal/predicate`, `internal/predicate/{filesystem,session,llm}` | Predicate port and its leaves |
| `internal/execute`, `internal/judge` | Runs one request with retries, and grades with a model |
| `internal/confine`, `internal/confine/{none,launch}` | Confine port, and its leaves: no sandbox, and the isolator of agent-launch |
| `internal/document`, `internal/model`, `internal/catalog`, `internal/settings`, `internal/budget` | Documents, plugin discovery, settings and caps |
| `internal/store`, `internal/baseline`, `internal/cost`, `internal/report`, `internal/migrate`, `internal/ablation` | Checkpoints, baselines, cost history, output, legacy conversion, rule ablation |

## Tasks

Run `ci-check` for the fast checks, and `ci-integration` to test the built binary against a fake `claude` without model runs.

| Task | Runs |
| --- | --- |
| `npx moon run agent-eval-go:ci-check` | Unit tests, `arch` tests, per-package coverage, lint, vet and build |
| `npx moon run agent-eval-go:ci-integration` | The built binary against a fake `claude` and the eval files of the plugins; no model runs |
