# Shared Workflow Go

Read Workflow bundles as typed values: check, decode and query them, and write no file.

- Keep the library read-only. The workflow skills own every bundle file and every schema; a caller passes the schema directories, and the library embeds no schema.
- Keep each finding one that `plan-bundle.py validate` reports, with the same path, line, level and message; only the YAML syntax and invalid-JSON messages differ. Port a rule change of the validator in the same change, with a case in `internal/parity`.
- Return a model only when no finding fails. Whether the generated `index.md` and `log.md` files are current is the writer's check.
- Keep the core on values: `pkg/frontmatter` is the YAML port and `goyaml` its adapter, the loader reaches the disk only through the read-only `fs.Reader` port of `shared-contract-go`, and only `pkg/wiring` binds `osfs` and `goyaml`. `internal/arch` enforces the dependency table.
- Unit tests use in-memory sources, `memfs` and `goyaml`. `go-test-integration` runs the validator through `uv` and stays out of `ci-check`.
