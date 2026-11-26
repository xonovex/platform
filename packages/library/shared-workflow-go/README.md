# Shared Workflow Go

Use this Go library to read a Workflow bundle, the `plans/<change>` directory of the workflow skills, as typed values: check it, decode its documents, and ask what a work package holds, what can start and how far each work item has come. It only reads; the workflow skills stay the only writers of a bundle.

A bundle yields a model only when no finding fails. The findings are a subset of the findings of the reference validator, `plan-bundle.py validate` of the `recording-handoff` skill, with the same path, line, severity and message, except that the YAML adapter writes its own syntax messages. The library does not check whether the generated `index.md` and `log.md` files are current, because only the writer generates them.

## Usage

```go
schemas, err := wiring.DefaultSchemas("packages/runtime/plugin/plugin-workflow/skills")
if err != nil {
	return err
}
result, err := wiring.Open("plans/invoice-feed", wiring.Schemas{Defaults: schemas})
if err != nil {
	return err // a directory or file that cannot be read
}
if result.Model == nil {
	return report(result.Findings) // the bundle is not valid
}
for _, pkg := range workpackage.Packages(*result.Model) {
	for _, item := range pkg.Order() {
		fmt.Println(item.ID, progress.Of(*result.Model, item).Stage())
	}
}
```

`wiring.OpenFamily` reads the roadmap and every bundle of a family directory, one that holds `roadmap.md`. It returns an `open.FamilyResult`: the findings of the roadmap, which carry the bare path `roadmap.md`, and the members. The roadmap is a typed document: the library checks it against its schema, then checks that every member bundle is listed once, that every bundle and `depends_on` name is a member, and that the dependencies hold no cycle and no self-reference. `wiring.Schemas.Added` names schema directories that win over the defaults on a shared schema name, as `--schemas` does for the validator.

A consumer with its own adapters calls `pkg/open` instead: `open.Registry`, `open.Bundle` and `open.Family` take the read-only `fs.Reader` port of `shared-contract-go` and a frontmatter decoder, and each schema tier names its own file system, so the default schemas can come from a plugin in memory while the bundle comes from the disk.

## Packages

Import the package that owns the concern.

| Package | Description |
| --- | --- |
| `pkg/wiring` | Composition root that binds the host disk and the YAML adapter |
| `pkg/open` | Reads bundles, families and the schema registry through the file-system and frontmatter ports |
| `pkg/bundle` | Reads one bundle from values: checks, then the model when no finding fails |
| `pkg/workflow` | Typed model: one type for each document type of schema version 1 |
| `pkg/workpackage` | Explicit and implicit work packages, ready and waiting work, order by `depends_on`, close-out |
| `pkg/progress` | Implementation notes, latest verdict, result of each criterion, delivery text and stage of a work item |
| `pkg/okf` | Open Knowledge Format v0.2: concept documents, reserved files and conformance |
| `pkg/schema` | The Workflow schema dialect: registry with tiers and validation with concept references |
| `pkg/check` | Schema application, relations between files, footnotes and placement |
| `pkg/loader` | Bundle walk, family detection, the roadmap file and schema directories through the file-system port |
| `pkg/frontmatter` | Frontmatter decoder port |
| `pkg/frontmatter/goyaml` | Decoder for the YAML subset of the validator |
| `pkg/report` | Finding codes and the finding order of the validator |
| `pkg/ecma` | ECMAScript text semantics: whitespace, UTF-16 order, number text and patterns |
| `pkg/timestamp` | Dates and timestamps with an offset |
| `pkg/pointer` | JSON Pointer construction |

## Tests

| Task | Covers |
| --- | --- |
| `go-test` | Unit tests with in-memory inputs |
| `go-test-arch` | Dependency table, adapters only in the composition root, no host access, clock, printing or package state |
| `go-test-integration` | Parity with the validator on the eval bundles of the workflow skills and on broken copies of one bundle; needs `uv` |
