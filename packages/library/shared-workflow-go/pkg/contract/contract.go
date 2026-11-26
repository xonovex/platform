// Package contract checks the schemas a consumer loaded against the keys the
// library reads. The CLI and the workflow plugin release on separate lines, so
// a newer library can meet older schemas; this check proves that every key the
// typed model reads exists, without tying the version numbers of the two.
package contract

import (
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/schema"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

// Problem tells why a schema fails the contract.
type Problem string

const (
	// SchemaMissing is a schema name that no loaded file declares.
	SchemaMissing Problem = "schema-missing"
	// SchemaUnusable is a schema that has, or references, a file with a finding.
	SchemaUnusable Problem = "schema-unusable"
	// KeyUndefined is a key that the schema does not define.
	KeyUndefined Problem = "key-undefined"
)

// Gap is one way the loaded schemas fail the keys of one document type. Key is
// empty unless the problem is KeyUndefined.
type Gap struct {
	Type    string
	Schema  string
	Key     string
	Problem Problem
}

// String names the type, the schema and, for a key, the key path.
func (g Gap) String() string {
	subject := g.Type + " (" + g.Schema + ")"
	switch g.Problem {
	case SchemaMissing:
		return subject + ": no loaded schema file declares " + g.Schema
	case SchemaUnusable:
		return subject + ": the schema " + g.Schema + " or a schema it references has errors"
	}
	return subject + ": the schema does not define the key " + g.Key
}

// Check returns every gap between the keys a library reads and the schemas of
// the registry, in the order of the keys. A type whose schema is missing or
// unusable is one gap; a key counts as defined when any alternative of a oneOf
// or any part of an allOf or a referenced schema defines it.
func Check(registry schema.Registry, read []workflow.DocumentKeys) []Gap {
	var gaps []Gap
	for _, document := range read {
		status, undefined := registry.Undefined(document.Schema, document.Keys)
		switch status {
		case schema.Missing:
			gaps = append(gaps, Gap{Type: document.Type, Schema: document.Schema, Problem: SchemaMissing})
		case schema.Unusable:
			gaps = append(gaps, Gap{Type: document.Type, Schema: document.Schema, Problem: SchemaUnusable})
		}
		for _, key := range undefined {
			gaps = append(gaps, Gap{Type: document.Type, Schema: document.Schema, Key: key, Problem: KeyUndefined})
		}
	}
	return gaps
}
