# moon-nix-update-vendor-hash

Use this command after a change to the `go.sum` of a Go tool that the flake publishes, when the `nix-package-check` of the tool fails. It refreshes the `vendorHash` of each tool in `nix/cli-tools.json`, or of the tools named as arguments: it clears the hash, builds the Go module set of the tool, and writes the hash that Nix reports.

## Usage

```bash
npx moon run :nix-vendor-hash-update
npx moon run :nix-vendor-hash-update -- agent-validate
```
