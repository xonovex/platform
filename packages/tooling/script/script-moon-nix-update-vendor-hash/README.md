# moon-nix-update-vendor-hash

Use this command to refresh the `vendorHash` of a Go tool that the flake publishes, when the `nix-package-check` of the tool fails after a change to its `go.sum`. It refreshes the hash of each tool in `nix/cli-tools.json`, or only of the tools named as arguments: it clears the hash, builds the Go module set of the tool, and writes the hash that Nix reports.

## Usage

Run the task without an argument to refresh every tool, or name tools after `--` to refresh only those.

```bash
npx moon run :nix-vendor-hash-update
npx moon run :nix-vendor-hash-update -- agent-validate
```
