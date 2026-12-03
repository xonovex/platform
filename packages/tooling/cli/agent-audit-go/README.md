# Agent Audit Go

Use this CLI to audit the source catalogs of skills and documents, compare a catalog with a base ref, and convert a `SOURCES.md` into `sources.json`.

## Installation

Install the command globally from npm. The package selects the binary for the platform; the supported platforms are Linux and macOS on x64 and arm64, and Windows on x64.

```bash
npm install -g @xonovex/agent-audit-go
```

Or install it with Nix on Linux, or on macOS on arm64. The flake of this repository builds it from source:

```bash
nix profile install github:xonovex/platform#agent-audit
```

## Commands

Run `agent-audit` with one of four commands: audit catalogs, convert a `SOURCES.md`, print the merged audit section, or print a shell completion script.

| Command | Does |
| --- | --- |
| `agent-audit sources [path...]` | Audits every catalog below each path, the current directory by default |
| `agent-audit convert <skill-directory \| SOURCES.md>` | Writes `sources.json` beside a `SOURCES.md` without losing a word |
| `agent-audit config show [--sources]` | Prints the merged audit section, and with `--sources` the layer and the file of each value |
| `agent-audit completion <shell>` | Prints a shell completion script |

### Audit options

Use these options to set the review windows, the comparison with a base ref and the output of an audit.

| Option | Effect |
| --- | --- |
| `--project FILE` | Project `agentic.json`, by default the nearest one from the working directory up to the repository root |
| `--max-age DAYS` | Days after which a review is overdue, 180 by default |
| `--version-max-age DAYS` | The window for a source that pins a version, 90 by default |
| `--fetch` | Reads the documents of web and http sources |
| `--pull` | Refreshes the tags of each checkout before the comparison |
| `--mark-reviewed` | Sets the review date of the sources to today, limited by `--match TITLE` |
| `--base REF` | Compares each catalog with the catalog at a git ref. A malformed base catalog fails the audit and names the ref and file |
| `--cover-dir DIR` | Directory whose Markdown files each need a source, `references` by default |
| `--format text\|json\|sarif`, `--json` | Output format |
| `--strict` | Fails on a warning as well |

The exit status is 0 when nothing reaches the failing level, 1 when a finding does, and 2 when the run could not complete.

The `maxAge`, `versionMaxAge` and `coverDir` keys of the `audit` section of `agentic.json` set the defaults of `--max-age`, `--version-max-age` and `--cover-dir`. `shared-config-go` merges the managed, user and project files, and a flag wins over every file. The audit only reads files, so the section needs no digest approval.

## Findings

A finding that reports a problem has one of these codes and a level: fail, drift or warn. A current catalog reports `audit.ok` at the level pass.

| Code | Level | Meaning |
| --- | --- | --- |
| `audit.review-overdue` | fail | The review window ran out |
| `audit.anchor-missing` | drift | A claim names an anchor that the source no longer holds |
| `audit.metadata-changed` | drift | A digest or pin no longer matches, or changed against the base ref without a review |
| `audit.git-file-changed` | drift | Watched files changed since the pin, or fed files changed without a review |
| `audit.behind-latest-tag` | warn | The pinned version is older than the latest release |
| `audit.provider-error`, `audit.provider-restricted` | fail, warn | A provider failed or refused to answer |
| `audit.reference-missing`, `audit.reference-dangling`, `audit.reference-uncovered` | fail | The mapping from sources to reference files is incomplete |
| `audit.source-removed`, `audit.review-regressed` | warn, fail | A comparison against the base ref found a dropped source or a review date that moved back |

## Layout

Start at `cmd/agent-audit`, the composition root. The pure checks are in `internal/rules`, and `internal/audit` composes them with the transports for one catalog.

| Package | Concern |
| --- | --- |
| `cmd/agent-audit` | Composition root |
| `internal/cmd` | Command tree, the driving adapter |
| `internal/audit` | Composes the rules with the transports for one catalog |
| `internal/rules` | Pure checks of review age, mapping, pins, anchors and observations |
| `internal/observe` | Transport port and registry |
| `internal/transport/{filesystem,git,http}` | Transports, bound in `internal/transport/plugins` |
| `internal/compare`, `internal/compare/gitbase`, `internal/gitfs` | Comparison with a base ref |
| `internal/stamp` | Writes review dates |
| `internal/legacy` | `SOURCES.md` converter |
| `internal/render` | Text, JSON and SARIF output |
| `internal/web` | Port for HTTP, with `nethttp` and a test double |

## Tasks

Run `ci-check` for the fast checks, and `ci-integration` to test the built binary and validate the source catalogs of the plugins.

| Task | Runs |
| --- | --- |
| `npx moon run agent-audit-go:ci-check` | Build, lint, vet, unit and architecture tests, coverage floors, format check |
| `npx moon run agent-audit-go:ci-integration` | The built binary against a real git repository and `httptest`, and the validation of every `sources.json` of the plugins |
