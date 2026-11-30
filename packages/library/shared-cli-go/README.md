# Shared CLI Go

Use this shared Go library for what the command layer of every command-line tool prints in the same form.

## Packages

Import the package that owns the required utility.

| Package          | Description                                       |
| ---------------- | ------------------------------------------------- |
| `pkg/completion` | The command that prints a shell completion script |
| `pkg/jsonout`    | Writes the JSON form of a result                  |

A package here knows no tool, no port and no adapter. `internal/arch` enforces this.
