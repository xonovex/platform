// Package frontmatter is the port that decodes the YAML of a frontmatter
// block. The core reads frontmatter only through Decoder, so the YAML library
// stays in an adapter and a unit test can drive the core with a stub.
package frontmatter

import "fmt"

// Document is one decoded YAML document. Value is nil, a bool, a float64, a
// string, a []any or a map[string]any, so every number is an ECMAScript
// Number and a timestamp stays a string. Lines maps the JSON Pointer of each
// value to the line it starts on in its file; "" is the root. Keys maps the
// JSON Pointer of each mapping to its keys in source order, which a Go map
// does not keep and the schema messages quote.
type Document struct {
	Value any
	Lines map[string]int
	Keys  map[string][]string
}

// SyntaxError reports YAML outside the supported subset, with the file line it
// was found on.
type SyntaxError struct {
	Line    int
	Message string
}

func (e *SyntaxError) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Message) }

// Decoder decodes the YAML text of one frontmatter block. firstLine is the line
// number of the first line of text in its file. A text outside the subset
// yields a *SyntaxError.
type Decoder interface {
	Decode(text string, firstLine int) (Document, error)
}
