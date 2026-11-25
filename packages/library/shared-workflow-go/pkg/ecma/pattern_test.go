package ecma_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
)

func TestPattern(t *testing.T) {
	tests := []struct {
		name, source, input string
		want                bool
	}{
		{"dollar ends the input", `^a$`, "a\n", false},
		{"dollar matches at the end", `^a$`, "a", true},
		{"escaped dollar is literal", `^a\$$`, "a$", true},
		{"dot stops at newline", `^a.b$`, "a\nb", false},
		{"dot stops at carriage return", `^a.b$`, "a\rb", false},
		{"dot stops at line separator", `^a.b$`, "a\u2028b", false},
		{"dot stops at paragraph separator", `^a.b$`, "a\u2029b", false},
		{"dot matches other", `^a.b$`, "axb", true},
		{"dot matches supplementary", `^a.b$`, "a\U0001F600b", true},
		{"escaped dot is literal", `^a\.b$`, "axb", false},
		{"space matches BOM", `^\s$`, "\ufeff", true},
		{"space matches nbsp", `^\s+$`, "\u00a0\u3000\u2003", true},
		{"space does not match zero width", `^\s$`, "\u200b", false},
		{"space does not match NEL", `^\s$`, "\u0085", false},
		{"not space excludes BOM", `^\S$`, "\ufeff", false},
		{"not space matches letter", `^\S$`, "a", true},
		{"space in class", `^[\sx]+$`, "x\ufeff x", true},
		{"space in class rejects", `^[\sx]+$`, "y", false},
		{"not space in class kept", `^[\S]$`, "a", true},
		{"dollar in class is literal", `^[$]$`, "$", true},
		{"dot in class is literal", `^[.]$`, "x", false},
		{"class ends at bracket", `^[a]$`, "a", true},
		{"escaped bracket in class", `^[\]]$`, "]", true},
		{"dot after class", `^[a].$`, "ab", true},
		{"trailing backslash", `a\`, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			re, err := ecma.Pattern(tt.source)
			if tt.source == `a\` {
				if err == nil {
					t.Fatal("want a compile error for a trailing backslash")
				}
				return
			}
			if err != nil {
				t.Fatalf("Pattern(%q): %v", tt.source, err)
			}
			if got := re.MatchString(tt.input); got != tt.want {
				t.Errorf("Pattern(%q).MatchString(%q) = %v, want %v", tt.source, tt.input, got, tt.want)
			}
		})
	}
}

func TestPatternRejectsWhatRE2Lacks(t *testing.T) {
	for _, source := range []string{`a(?=b)`, `(a)\1`, `a(?!b)`, `(`} {
		if _, err := ecma.Pattern(source); err == nil {
			t.Errorf("Pattern(%q) compiled, want an error", source)
		}
	}
}
