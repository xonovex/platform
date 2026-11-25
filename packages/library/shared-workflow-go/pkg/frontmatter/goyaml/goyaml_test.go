package goyaml_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
)

func decode(text string, firstLine int) (frontmatter.Document, error) {
	return goyaml.New().Decode(text, firstLine)
}

func TestDecodeValues(t *testing.T) {
	tests := []struct {
		name string
		text string
		want any
	}{
		{"empty text", "", nil},
		{"only a comment", "# note\n", nil},
		{"null scalar", "~", nil},
		{"map", "a: 1\nb: x\n", map[string]any{"a": 1.0, "b": "x"}},
		{"nested", "a:\n  b:\n    - 1\n    - two\n", map[string]any{"a": map[string]any{"b": []any{1.0, "two"}}}},
		{"empty value is null", "a:\nb: ''\n", map[string]any{"a": nil, "b": ""}},
		{"flow", "a: [1, {b: c}, [d]]\n", map[string]any{"a": []any{1.0, map[string]any{"b": "c"}, []any{"d"}}}},
		{"BOM and CRLF", "\ufeffa: 1\r\nb: 2\r\n", map[string]any{"a": 1.0, "b": 2.0}},
		{"lone CR", "a: 1\rb: 2\r", map[string]any{"a": 1.0, "b": 2.0}},
		{"indented marker is text", "a: |\n  ---\n", map[string]any{"a": "---\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decode(tt.text, 1)
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if !reflect.DeepEqual(got.Value, tt.want) {
				t.Errorf("Value = %#v, want %#v", got.Value, tt.want)
			}
		})
	}
}

func TestDecodeScalars(t *testing.T) {
	tests := []struct {
		text string
		want any
	}{
		{"null", nil}, {"Null", nil}, {"NULL", nil}, {"~", nil},
		{"true", true}, {"True", true}, {"TRUE", true},
		{"false", false}, {"False", false}, {"FALSE", false},
		// YAML 1.1 words stay text under the 1.2 core schema.
		{"yes", "yes"}, {"No", "No"}, {"on", "on"}, {"off", "off"}, {"y", "y"},
		{"0", 0.0}, {"-5", -5.0}, {"+7", 7.0}, {"007", 7.0},
		{"0o17", 15.0}, {"0x1F", 31.0}, {"0xff", 255.0},
		{"9007199254740991", 9007199254740991.0},
		{"-9007199254740991", -9007199254740991.0},
		{"1.5", 1.5}, {"-1.5", -1.5}, {".5", 0.5}, {"5.", 5.0}, {"1e3", 1000.0},
		{"1E-2", 0.01}, {"+1.5e+2", 150.0},
		{"1e999", math.Inf(1)}, {"-1e999", math.Inf(-1)},
		{".inf", math.Inf(1)}, {".Inf", math.Inf(1)}, {".INF", math.Inf(1)},
		{"+.inf", math.Inf(1)}, {"-.inf", math.Inf(-1)},
		{"2026-10-27", "2026-10-27"},
		{"2026-10-27T09:30:00Z", "2026-10-27T09:30:00Z"},
		{"0b101", "0b101"}, {"1_000", "1_000"}, {"0o8", "0o8"}, {"1e", "1e"}, {"abc", "abc"},
		{"'true'", "true"}, {`"1"`, "1"}, {`""`, ""}, {"'~'", "~"},
		{"|\n  1\n", "1\n"}, {">\n  a\n  b\n", "a b\n"},
	}
	for _, tt := range tests {
		got, err := decode("k: "+tt.text, 1)
		if err != nil {
			t.Errorf("Decode(%q): %v", tt.text, err)
			continue
		}
		if !reflect.DeepEqual(got.Value, map[string]any{"k": tt.want}) {
			t.Errorf("Decode(%q) = %#v, want %#v", tt.text, got.Value, tt.want)
		}
	}
}

func TestDecodeNaN(t *testing.T) {
	for _, text := range []string{".nan", ".NaN", ".NAN"} {
		got, err := decode("k: "+text, 1)
		if err != nil {
			t.Fatalf("Decode(%q): %v", text, err)
		}
		if v, ok := got.Value.(map[string]any)["k"].(float64); !ok || !math.IsNaN(v) {
			t.Errorf("Decode(%q) = %#v, want NaN", text, got.Value)
		}
	}
}

func TestDecodeRootScalarAndIntegerRange(t *testing.T) {
	got, err := decode("42", 1)
	if err != nil || got.Value != 42.0 {
		t.Errorf("root scalar = %#v, %v", got.Value, err)
	}
	if got.Lines[""] != 1 {
		t.Errorf("root line = %d, want 1", got.Lines[""])
	}
}

func TestDecodeLines(t *testing.T) {
	text := "title: x\nowner:\n  name: y\n  tags:\n    - a\n    - b: 1\n      c: 2\nflow: [1, 2]\n"
	want := map[string]int{
		"":                1,
		"/title":          1,
		"/owner":          2,
		"/owner/name":     3,
		"/owner/tags":     4,
		"/owner/tags/0":   5,
		"/owner/tags/1":   6,
		"/owner/tags/1/b": 6,
		"/owner/tags/1/c": 7,
		"/flow":           8,
		"/flow/0":         8,
		"/flow/1":         8,
	}
	got, err := decode(text, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Lines, want) {
		t.Errorf("Lines = %v, want %v", got.Lines, want)
	}
}

func TestDecodeLinesWithFirstLine(t *testing.T) {
	got, err := decode("a: 1\nb:\n  - c\n  - d: 2\n", 2)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"": 2, "/a": 2, "/b": 3, "/b/0": 4, "/b/1": 5, "/b/1/d": 5}
	if !reflect.DeepEqual(got.Lines, want) {
		t.Errorf("Lines = %v, want %v", got.Lines, want)
	}
}

func TestDecodeLinesEscapeKeys(t *testing.T) {
	got, err := decode("a/b: 1\nc~d: 2\n", 10)
	if err != nil {
		t.Fatal(err)
	}
	if got.Lines["/a~1b"] != 10 || got.Lines["/c~0d"] != 11 {
		t.Errorf("Lines = %v", got.Lines)
	}
}

func TestDecodeEmptyLinesAreNotNil(t *testing.T) {
	for _, text := range []string{"", "# c"} {
		got, err := decode(text, 5)
		if err != nil || got.Lines == nil || len(got.Lines) != 0 {
			t.Errorf("Decode(%q) = %#v, %v; want empty non-nil Lines", text, got, err)
		}
	}
}

func TestDecodeRejects(t *testing.T) {
	tests := []struct {
		name string
		text string
		line int
		msg  string
	}{
		{"alias", "a: &x 1\nb: *x\n", 1, "unsupported YAML construct: anchor"},
		{"alias without anchor", "a: 1\nb: *x\n", 2, "unsupported YAML construct: alias"},
		{"alias in flow", "a: [*x]\n", 1, "unsupported YAML construct: alias"},
		{"flow pair", "a: [b: 1]\n", 1, "unsupported YAML construct: flow pair"},
		{"flow pair at root", "x: 1\ny:\n  - [\"k\": v]\n", 3, "unsupported YAML construct: flow pair"},
		{"anchor on value", "a: &x 1\n", 1, "unsupported YAML construct: anchor"},
		{"anchor on mapping", "a: &x\n  b: 1\n", 1, "unsupported YAML construct: anchor"},
		{"anchor on key", "&k a: 1\n", 1, "unsupported YAML construct: anchor"},
		{"tag on value", "a: !!str 1\n", 1, "unsupported YAML construct: tag"},
		{"custom tag", "a: !foo bar\n", 1, "unsupported YAML construct: tag"},
		{"tag on key", "!!str a: 1\n", 1, "unsupported YAML construct: tag"},
		{"tag on sequence", "a: !!seq [1]\n", 1, "unsupported YAML construct: tag"},
		{"complex key sequence", "? [a, b]\n: 1\n", 1, "unsupported YAML construct: complex key"},
		{"complex key mapping", "? {a: 1}\n: 2\n", 1, "unsupported YAML construct: complex key"},
		{"alias key", "a: &x k\n*x : 1\n", 1, "unsupported YAML construct: anchor"},
		{"duplicate key", "a: 1\nb: 2\na: 3\n", 3, `duplicate key "a"`},
		{"duplicate nested key", "o:\n  k: 1\n  k: 2\n", 3, `duplicate key "k"`},
		{"duplicate key by text", "1: a\n'1': b\n", 2, `duplicate key "1"`},
		{"multi-document", "a: 1\n---\nb: 2\n", 2, "unsupported YAML construct: multi-document stream"},
		{"document start first", "---\na: 1\n", 1, "unsupported YAML construct: multi-document stream"},
		{"document start with text", "--- a\n", 1, "unsupported YAML construct: multi-document stream"},
		{"document start with tab", "---\tx\n", 1, "unsupported YAML construct: multi-document stream"},
		{"document end", "a: 1\n...\n", 2, "unsupported YAML construct: multi-document stream"},
		{"directive", "%YAML 1.2\na: 1\n", 1, "unsupported YAML construct: directive"},
		{"directive after text", "a: 1\n%TAG ! x\n", 2, "unsupported YAML construct: directive"},
		{"integer too large", "a: 9007199254740992\n", 1, "integer 9007199254740992 is too large to hold exactly"},
		{"negative integer too large", "a:\n  - -9007199254740992\n", 2, "integer -9007199254740992 is too large to hold exactly"},
		{"integer beyond int64", "a: 99999999999999999999\n", 1, "integer 99999999999999999999 is too large to hold exactly"},
		{"hex too large", "a: 0x20000000000000\n", 1, "integer 0x20000000000000 is too large to hold exactly"},
		{"octal too large", "a: 0o1000000000000000000000\n", 1, "integer 0o1000000000000000000000 is too large to hold exactly"},
		{"syntax error", "a: 1\nb: [1,\n", 2, "did not find expected node content"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decode(tt.text, 1)
			var se *frontmatter.SyntaxError
			if !errors.As(err, &se) {
				if tt.line == 0 {
					return
				}
				t.Fatalf("err = %v, want a *SyntaxError", err)
			}
			if tt.line == 0 {
				return
			}
			if se.Line != tt.line || se.Message != tt.msg {
				t.Errorf("error = line %d %q, want line %d %q", se.Line, se.Message, tt.line, tt.msg)
			}
		})
	}
}

func TestDecodeRejectsAliasValue(t *testing.T) {
	_, err := decode("a: &x 1\nb: *x\n", 1)
	var se *frontmatter.SyntaxError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v", err)
	}
	// The anchor on line 1 is found first, as the walk goes in document order.
	if se.Line != 1 {
		t.Errorf("line = %d", se.Line)
	}
}

func TestDecodeErrorLinesFollowFirstLine(t *testing.T) {
	_, err := decode("a: 1\na: 2\n", 10)
	var se *frontmatter.SyntaxError
	if !errors.As(err, &se) || se.Line != 11 {
		t.Errorf("err = %v, want line 11", err)
	}
	_, err = decode("a: 1\n---\n", 10)
	if !errors.As(err, &se) || se.Line != 11 {
		t.Errorf("marker err = %v, want line 11", err)
	}
	_, err = decode("a: 1\nb: [1,\n", 10)
	if !errors.As(err, &se) || se.Line != 11 {
		t.Errorf("syntax err = %v, want line 11", err)
	}
}

func TestDecodeLibraryErrorWithoutLine(t *testing.T) {
	// A library message with no line prefix is reported on the first line.
	_, err := decode("a: \xff", 7)
	var se *frontmatter.SyntaxError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v", err)
	}
	if se.Line != 7 || se.Message == "" || strings.HasPrefix(se.Message, "yaml: ") {
		t.Errorf("error = line %d %q", se.Line, se.Message)
	}
}
