package okf_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
)

// fixed is a decoder that returns one document and records no key order.
type fixed struct{ document frontmatter.Document }

func (f fixed) Decode(string, int) (frontmatter.Document, error) { return f.document, nil }

func TestOrderedKeepsTheSourceOrderOfEveryMapping(t *testing.T) {
	d := okf.Read(okf.File{Path: "plan.md", Text: "---\nzeta: 1\n\"2\": x\nalpha:\n  - {y: 1, b: 2}\n  - text\n---\n"}, goyaml.New())
	want := &ecma.Object{
		Order: []string{"zeta", "2", "alpha"},
		Values: map[string]any{
			"zeta":  1.0,
			"2":     "x",
			"alpha": []any{&ecma.Object{Order: []string{"y", "b"}, Values: map[string]any{"y": 1.0, "b": 2.0}}, "text"},
		},
	}
	got := d.Ordered()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Ordered() = %#v, want %#v", got, want)
	}
	// The ECMAScript property order puts an array index first.
	if keys := got.(*ecma.Object).Keys(); !reflect.DeepEqual(keys, []string{"2", "zeta", "alpha"}) {
		t.Errorf("Keys() = %v", keys)
	}
}

func TestOrderedFallsBackToPropertyOrderWithoutKeys(t *testing.T) {
	decoder := fixed{frontmatter.Document{Value: map[string]any{"zeta": 1.0, "alpha": 2.0}}}
	d := okf.Read(okf.File{Path: "plan.md", Text: "---\nignored: true\n---\n"}, decoder)
	want := &ecma.Object{Order: []string{"alpha", "zeta"}, Values: map[string]any{"zeta": 1.0, "alpha": 2.0}}
	if got := d.Ordered(); !reflect.DeepEqual(got, want) {
		t.Errorf("Ordered() = %#v, want %#v", got, want)
	}
}

func TestOrderedOfAScalarAndOfNoFrontmatter(t *testing.T) {
	if got := okf.Read(okf.File{Path: "a.md", Text: "---\nplain\n---\n"}, goyaml.New()).Ordered(); got != "plain" {
		t.Errorf("Ordered() = %#v", got)
	}
	if got := okf.Read(okf.File{Path: "a.md", Text: "# A\n"}, goyaml.New()).Ordered(); got != nil {
		t.Errorf("Ordered() = %#v", got)
	}
}
