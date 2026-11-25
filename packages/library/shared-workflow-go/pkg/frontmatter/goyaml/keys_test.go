package goyaml_test

import (
	"reflect"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/frontmatter/goyaml"
)

func TestDecodeRecordsTheKeyOrderOfEveryMapping(t *testing.T) {
	document, err := goyaml.New().Decode("zeta: 1\nalpha:\n  - {y: 1, b: 2}\nempty: {}\n", 2)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"":         {"zeta", "alpha", "empty"},
		"/alpha/0": {"y", "b"},
		"/empty":   {},
	}
	if !reflect.DeepEqual(document.Keys, want) {
		t.Errorf("Keys = %v, want %v", document.Keys, want)
	}
}
