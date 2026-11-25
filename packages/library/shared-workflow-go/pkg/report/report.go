// Package report builds the findings of a bundle check on the shared finding
// model, one code for each layer, and puts them in the order of the reference
// validator: by path, line, level and message.
package report

import (
	"sort"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
)

// Check names the check every finding of the library belongs to.
const Check = "workflow-bundle"

// The codes name the layer that found a problem.
const (
	// OKF is the Open Knowledge Format conformance of a file.
	OKF = "okf"
	// Frontmatter is YAML outside the supported subset; the text of its message
	// comes from the frontmatter adapter.
	Frontmatter = "frontmatter"
	// SchemaFile is a schema file that is not valid in the schema dialect.
	SchemaFile = "schema-file"
	// Schema is a document that breaks the schema it names.
	Schema = "schema"
	// Relation is a rule between files that no schema can express.
	Relation = "relation"
	// Footnote is a footnote of a body that does not match the sources.
	Footnote = "footnote"
	// Placement is a file outside the directory or name rule of its type.
	Placement = "placement"
	// Model is a valid document that the typed model cannot read.
	Model = "model"
)

// Error returns a failing finding.
func Error(code, path string, line int, message string) findings.Finding {
	return findings.Finding{Check: Check, Level: findings.Fail, Code: code, Path: path, Line: line, Message: message}
}

// Warning returns a finding that does not block the model.
func Warning(code, path string, line int, message string) findings.Finding {
	return findings.Finding{Check: Check, Level: findings.Warn, Code: code, Path: path, Line: line, Message: message}
}

// Sort removes repeated findings and orders the rest by path, line, level and
// message, each text in UTF-16 order. It returns a new slice.
func Sort(list []findings.Finding) []findings.Finding {
	seen := map[findings.Finding]bool{}
	out := make([]findings.Finding, 0, len(list))
	for _, f := range list {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if c := ecma.Compare(a.Path, b.Path); c != 0 {
			return c < 0
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if c := ecma.Compare(string(a.Level), string(b.Level)); c != 0 {
			return c < 0
		}
		return ecma.Less(a.Message, b.Message)
	})
	return out
}

// Fails reports whether any finding fails.
func Fails(list []findings.Finding) bool {
	for _, f := range list {
		if f.Level == findings.Fail {
			return true
		}
	}
	return false
}
