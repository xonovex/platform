// Package goyaml implements the frontmatter port on go.yaml.in/yaml/v3. The
// library parses the YAML structure; the adapter walks the node tree, rejects
// every construct outside the subset of the Workflow contract (anchors,
// aliases, tags, complex keys, duplicate keys, directives and several
// documents) and resolves a plain scalar with the YAML 1.2 core schema, so a
// timestamp stays a string.
package goyaml

import (
	"errors"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	yaml "go.yaml.in/yaml/v3"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
)

// Decoder decodes frontmatter with go.yaml.in/yaml/v3.
type Decoder struct{}

var _ frontmatter.Decoder = Decoder{}

// New returns the decoder.
func New() Decoder { return Decoder{} }

var (
	documentMarker = regexp.MustCompile(`^(?:---|\.\.\.)(?:[ \t]|$)`)
	lineBreak      = regexp.MustCompile(`\r\n?`)
	libraryLine    = regexp.MustCompile(`^yaml: line ([0-9]+): (.*)$`)
	unknownAnchor  = regexp.MustCompile(`^yaml: unknown anchor '(.*)' referenced$`)
	integer        = regexp.MustCompile(`^(?:[-+]?[0-9]+|0o[0-7]+|0x[0-9a-fA-F]+)$`)
	float          = regexp.MustCompile(`^[-+]?(?:\.[0-9]+|[0-9]+(?:\.[0-9]*)?)(?:[eE][-+]?[0-9]+)?$`)
	infinity       = regexp.MustCompile(`^[-+]?\.(?:inf|Inf|INF)$`)
	notANumber     = regexp.MustCompile(`^\.(?:nan|NaN|NAN)$`)
)

const maxSafeInteger = 1<<53 - 1

// walker turns the node tree into values; offset converts a line of the text
// into a line of its file.
type walker struct {
	offset int
	lines  map[string]int
	keys   map[string][]string
}

func fail(line int, message string) error {
	return &frontmatter.SyntaxError{Line: line, Message: message}
}

func unsupported(line int, name string) error {
	return fail(line, "unsupported YAML construct: "+name)
}

// Decode parses one YAML document of the subset.
func (Decoder) Decode(text string, firstLine int) (frontmatter.Document, error) {
	text = lineBreak.ReplaceAllString(strings.TrimPrefix(text, "\ufeff"), "\n")
	for i, raw := range strings.Split(text, "\n") {
		if documentMarker.MatchString(raw) {
			return frontmatter.Document{}, unsupported(firstLine+i, "multi-document stream")
		}
		if strings.HasPrefix(raw, "%") {
			return frontmatter.Document{}, unsupported(firstLine+i, "directive")
		}
	}
	w := walker{offset: firstLine - 1, lines: map[string]int{}, keys: map[string][]string{}}
	var root yaml.Node
	err := yaml.NewDecoder(strings.NewReader(text)).Decode(&root)
	if errors.Is(err, io.EOF) || err == nil && len(root.Content) == 0 {
		return frontmatter.Document{Lines: w.lines, Keys: w.keys}, nil
	}
	if err != nil {
		return frontmatter.Document{}, w.libraryError(err, text, firstLine)
	}
	value, err := w.value(root.Content[0], "")
	if err != nil {
		return frontmatter.Document{}, err
	}
	return frontmatter.Document{Value: value, Lines: w.lines, Keys: w.keys}, nil
}

func (w walker) libraryError(err error, text string, firstLine int) error {
	message := err.Error()
	if m := unknownAnchor.FindStringSubmatch(message); m != nil {
		// The library names the anchor but not the line, so the line is the
		// first one that holds the alias.
		line := firstLine
		for i, raw := range strings.Split(text, "\n") {
			if strings.Contains(raw, "*"+m[1]) {
				line = firstLine + i
				break
			}
		}
		return unsupported(line, "alias")
	}
	if m := libraryLine.FindStringSubmatch(message); m != nil {
		line, _ := strconv.Atoi(m[1])
		return fail(w.offset+line, m[2])
	}
	return fail(firstLine, strings.TrimPrefix(message, "yaml: "))
}

func (w walker) locate(at string, line int) {
	if _, ok := w.lines[at]; !ok {
		w.lines[at] = w.offset + line
	}
}

// value converts one node. An alias never reaches the walk: the walk meets its
// anchor first and rejects it, and an alias without an anchor fails in the
// library, which libraryError maps to the alias message.
func (w walker) value(node *yaml.Node, at string) (any, error) {
	line := w.offset + node.Line
	switch {
	case node.Anchor != "":
		return nil, unsupported(line, "anchor")
	case node.Style&yaml.TaggedStyle != 0:
		return nil, unsupported(line, "tag")
	}
	w.locate(at, node.Line)
	switch node.Kind {
	case yaml.MappingNode:
		return w.mapping(node, at)
	case yaml.SequenceNode:
		items := make([]any, 0, len(node.Content))
		for i, child := range node.Content {
			if isFlowPair(child) {
				return nil, unsupported(w.offset+child.Line, "flow pair")
			}
			item, err := w.value(child, pointer.Index(at, i))
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, nil
	}
	if node.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle|yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return node.Value, nil
	}
	return resolvePlain(node.Value, line)
}

// isFlowPair reports a "key: value" entry written directly in a flow sequence.
// The library builds the same node as for a braced mapping, but a braced one
// starts at its brace and a pair at its key.
func isFlowPair(node *yaml.Node) bool {
	if node.Kind != yaml.MappingNode || node.Style&yaml.FlowStyle == 0 || len(node.Content) == 0 {
		return false
	}
	key := node.Content[0]
	return node.Line == key.Line && node.Column == key.Column
}

func (w walker) mapping(node *yaml.Node, at string) (any, error) {
	object := make(map[string]any, len(node.Content)/2)
	w.keys[at] = []string{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		keyNode, valueNode := node.Content[i], node.Content[i+1]
		line := w.offset + keyNode.Line
		switch {
		case keyNode.Kind != yaml.ScalarNode:
			return nil, unsupported(line, "complex key")
		case keyNode.Anchor != "":
			return nil, unsupported(line, "anchor")
		case keyNode.Style&yaml.TaggedStyle != 0:
			return nil, unsupported(line, "tag")
		}
		key := keyNode.Value
		if _, repeated := object[key]; repeated {
			return nil, fail(line, `duplicate key "`+key+`"`)
		}
		child := pointer.Key(at, key)
		w.locate(child, keyNode.Line)
		value, err := w.value(valueNode, child)
		if err != nil {
			return nil, err
		}
		object[key] = value
		w.keys[at] = append(w.keys[at], key)
	}
	return object, nil
}

// resolvePlain resolves a plain scalar with the YAML 1.2 core schema.
func resolvePlain(text string, line int) (any, error) {
	switch text {
	case "", "~", "null", "Null", "NULL":
		return nil, nil
	case "true", "True", "TRUE":
		return true, nil
	case "false", "False", "FALSE":
		return false, nil
	}
	switch {
	case integer.MatchString(text):
		value, ok := parseInteger(text)
		if !ok || math.Abs(value) > maxSafeInteger {
			return nil, fail(line, "integer "+text+" is too large to hold exactly")
		}
		return value, nil
	case float.MatchString(text):
		// A value beyond the float64 range parses as an infinity, as in
		// ECMAScript, and the range error carries nothing more.
		value, _ := strconv.ParseFloat(text, 64)
		return value, nil
	case infinity.MatchString(text):
		if strings.HasPrefix(text, "-") {
			return math.Inf(-1), nil
		}
		return math.Inf(1), nil
	case notANumber.MatchString(text):
		return math.NaN(), nil
	}
	return text, nil
}

func parseInteger(text string) (float64, bool) {
	base, digits := 10, text
	switch {
	case strings.HasPrefix(text, "0o"):
		base, digits = 8, text[2:]
	case strings.HasPrefix(text, "0x"):
		base, digits = 16, text[2:]
	}
	value, err := strconv.ParseInt(digits, base, 64)
	if err != nil {
		return 0, false
	}
	return float64(value), true
}
