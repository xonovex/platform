package ecma_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
)

func TestIsWhitespace(t *testing.T) {
	tests := []struct {
		r    rune
		want bool
	}{
		{' ', true}, {'\t', true}, {'\n', true}, {'\v', true}, {'\f', true}, {'\r', true},
		{'\u00a0', true}, {'\u1680', true}, {'\u2000', true}, {'\u200a', true},
		{'\u2028', true}, {'\u2029', true}, {'\u202f', true}, {'\u205f', true},
		{'\u3000', true}, {0xfeff, true},
		{'a', false}, {'\u200b', false}, {'\u0085', false}, {'\u180e', false},
	}
	for _, tt := range tests {
		if got := ecma.IsWhitespace(tt.r); got != tt.want {
			t.Errorf("IsWhitespace(%U) = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestTrim(t *testing.T) {
	tests := []struct{ name, in, trim, trimEnd string }{
		{"empty", "", "", ""},
		{"ascii", "  a b \n", "a b", "  a b"},
		{"bom and nbsp", "\ufeff\u00a0a\u3000\u2028", "a", "\ufeff\u00a0a"},
		{"zero width space kept", "\u200ba\u200b", "\u200ba\u200b", "\u200ba\u200b"},
		{"all white", " \t\r\n", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ecma.Trim(tt.in); got != tt.trim {
				t.Errorf("Trim = %q, want %q", got, tt.trim)
			}
			if got := ecma.TrimEnd(tt.in); got != tt.trimEnd {
				t.Errorf("TrimEnd = %q, want %q", got, tt.trimEnd)
			}
		})
	}
}

func TestCollapse(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"  a \t\n b\u00a0\u00a0c  ", "a b c"},
		{"\ufeffa\u2028b\ufeff", "a b"},
		{" \n ", ""},
	}
	for _, tt := range tests {
		if got := ecma.Collapse(tt.in); got != tt.want {
			t.Errorf("Collapse(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name, a, b string
		want       int
	}{
		{"equal", "abc", "abc", 0},
		{"empty", "", "", 0},
		{"less", "a", "b", -1},
		{"greater", "b", "a", 1},
		{"prefix shorter first", "ab", "abc", -1},
		{"prefix longer last", "abc", "ab", 1},
		// U+10000 is the surrogate pair D800 DC00, which sorts before U+FFFF
		// in UTF-16 order although it is greater in code points.
		{"supplementary before U+FFFF", "\U00010000", "\uffff", -1},
		{"U+FFFF after supplementary", "\uffff", "\U00010000", 1},
		{"supplementary against U+E000", "\U0001F600", "\ue000", -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ecma.Compare(tt.a, tt.b); got != tt.want {
				t.Errorf("Compare = %d, want %d", got, tt.want)
			}
			if got := ecma.Less(tt.a, tt.b); got != (tt.want < 0) {
				t.Errorf("Less = %v, want %v", got, tt.want < 0)
			}
		})
	}
}

func TestIsInteger(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want bool
	}{
		{"whole", float64(3), true},
		{"zero", float64(0), true},
		{"negative whole", float64(-4), true},
		{"fraction", 1.5, false},
		{"positive infinity", math.Inf(1), false},
		{"negative infinity", math.Inf(-1), false},
		{"nan", math.NaN(), false},
		{"int is not a Number", 3, false},
		{"string", "3", false},
		{"nil", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ecma.IsInteger(tt.in); got != tt.want {
				t.Errorf("IsInteger(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestNumber(t *testing.T) {
	tests := []struct {
		in   float64
		want string
	}{
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{1, "1"},
		{-1, "-1"},
		{100, "100"},
		{1.5, "1.5"},
		{-1.5, "-1.5"},
		{sum(0.1, 0.2), "0.30000000000000004"},
		{123456789012345680000, "123456789012345680000"},
		{1e21, "1e+21"},
		{1.5e21, "1.5e+21"},
		{-1e21, "-1e+21"},
		{1e-6, "0.000001"},
		{1e-7, "1e-7"},
		{1.5e-7, "1.5e-7"},
		{-1e-7, "-1e-7"},
		{0.5, "0.5"},
		{0.000123, "0.000123"},
		{9007199254740991, "9007199254740991"},
		{5e-324, "5e-324"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
	}
	for _, tt := range tests {
		if got := ecma.Number(tt.in); got != tt.want {
			t.Errorf("Number(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestObjectKeys(t *testing.T) {
	o := &ecma.Object{
		Order:  []string{"b", "10", "a", "2", "01", "4294967295", "4294967294", "", "-1", "1x"},
		Values: map[string]any{},
	}
	want := []string{"2", "10", "4294967294", "b", "a", "01", "4294967295", "", "-1", "1x"}
	if got := o.Keys(); !reflect.DeepEqual(got, want) {
		t.Errorf("Object.Keys = %q, want %q", got, want)
	}
}

func TestKeys(t *testing.T) {
	m := map[string]any{"b": 1, "a": 2, "10": 3, "9": 4, "\U00010000": 5, "\uffff": 6}
	want := []string{"9", "10", "a", "b", "\U00010000", "\uffff"}
	if got := ecma.Keys(m); !reflect.DeepEqual(got, want) {
		t.Errorf("Keys = %q, want %q", got, want)
	}
	if got := ecma.Keys(nil); len(got) != 0 {
		t.Errorf("Keys(nil) = %q, want none", got)
	}
}

func TestStringify(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "null"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"number", float64(1), "1"},
		{"exponent", 1e21, "1e+21"},
		{"nan", math.NaN(), "null"},
		{"infinity", math.Inf(1), "null"},
		{"negative infinity", math.Inf(-1), "null"},
		{"negative zero", math.Copysign(0, -1), "0"},
		{"string", "a", `"a"`},
		{"escapes", "\"\\\b\f\n\r\t", `"\"\\\b\f\n\r\t"`},
		{"control", "\x00\x01\x1f", `"\u0000\u0001\u001f"`},
		{"unicode kept", "\u00e9\u2028\U0001F600\x7f", "\"\u00e9\u2028\U0001F600\x7f\""},
		{"empty array", []any{}, "[]"},
		{"array", []any{nil, "a", float64(2), []any{true}}, `[null,"a",2,[true]]`},
		{"empty map", map[string]any{}, "{}"},
		{"map order", map[string]any{"b": 1.0, "a": nil, "2": "x", "1": "y"}, `{"1":"y","2":"x","a":null,"b":1}`},
		{"object order", &ecma.Object{Order: []string{"z", "a", "1"}, Values: map[string]any{"z": 1.0, "a": []any{}, "1": false}}, `{"1":false,"z":1,"a":[]}`},
		{"unsupported type", 3, "null"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ecma.Stringify(tt.in); got != tt.want {
				t.Errorf("Stringify = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{"string", "a", "a"},
		{"nil", nil, "null"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"number", 0.5, "0.5"},
		{"nan", math.NaN(), "NaN"},
		{"empty array", []any{}, ""},
		{"array with null", []any{"a", nil, float64(1), []any{"b", "c"}}, "a,,1,b,c"},
		{"map", map[string]any{"a": 1.0}, "[object Object]"},
		{"object", &ecma.Object{}, "[object Object]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ecma.String(tt.in); got != tt.want {
				t.Errorf("String = %q, want %q", got, tt.want)
			}
		})
	}
}

// sum adds at run time, since a constant expression is exact and gives 0.3.
func sum(a, b float64) float64 { return a + b }
