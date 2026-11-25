package pointer_test

import (
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
)

func TestSegment(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""},
		{"a", "a"},
		{"a/b", "a~1b"},
		{"a~b", "a~0b"},
		{"~/", "~0~1"},
		{"~1", "~01"},
	}
	for _, tt := range tests {
		if got := pointer.Segment(tt.in); got != tt.want {
			t.Errorf("Segment(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestKeyAndIndex(t *testing.T) {
	if got := pointer.Key("", "a/b"); got != "/a~1b" {
		t.Errorf("Key = %q", got)
	}
	if got := pointer.Index("/items", 12); got != "/items/12" {
		t.Errorf("Index = %q", got)
	}
	if got := pointer.Index(pointer.Key("", "x"), 0); got != "/x/0" {
		t.Errorf("nested = %q", got)
	}
}
