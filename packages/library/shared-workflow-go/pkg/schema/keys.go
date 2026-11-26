package schema

import (
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
)

// itemsToken is the path token of the entries of an array.
const itemsToken = "[]"

// Undefined returns the key paths that the schema with the given name does not
// define, in the order given. A path joins property names with a dot and marks
// the entries of an array with [] before the dot, as in findings[].review. A
// key counts as defined when the schema, a schema it references, or any
// alternative of its allOf or oneOf lists it as a property; a property that
// only must be absent defines nothing. The status is Missing when no loaded
// file declares the name and Unusable when the schema, or a file it
// references, has a finding; the list is then empty.
func (r Registry) Undefined(name string, paths []string) (Status, []string) {
	f := r.byName[name]
	if f == nil {
		return Missing, nil
	}
	if !r.usable(f, map[string]bool{}) {
		return Unusable, nil
	}
	var missing []string
	for _, path := range paths {
		if !r.reaches(f, f.document, tokens(path), 0) {
			missing = append(missing, path)
		}
	}
	return Applied, missing
}

// tokens splits a key path into property names and entry markers.
func tokens(path string) []string {
	var out []string
	for _, part := range strings.Split(path, ".") {
		if name, isList := strings.CutSuffix(part, itemsToken); isList {
			out = append(out, name, itemsToken)
		} else {
			out = append(out, part)
		}
	}
	return out
}

// reaches reports whether the schema node defines every token of the path in
// turn. It follows $ref, allOf and oneOf without consuming a token, and a
// property or the items of an array by consuming one. The depth bound ends a
// reference loop.
func (r Registry) reaches(f *file, node any, path []string, depth int) bool {
	if len(path) == 0 {
		return true
	}
	object, isSchema := node.(*ecma.Object)
	if !isSchema || depth > maxDepth {
		return false
	}
	if child := member(object, path[0]); child != nil && !isAbsent(child) && r.reaches(f, child, path[1:], depth+1) {
		return true
	}
	if ref, isRef := object.Values["$ref"].(string); isRef {
		if target, resolved, found := r.resolve(f, ref); found && r.reaches(target, resolved, path, depth+1) {
			return true
		}
	}
	for _, keyword := range []string{"allOf", "oneOf"} {
		alternatives, _ := object.Values[keyword].([]any)
		for _, alternative := range alternatives {
			if r.reaches(f, alternative, path, depth+1) {
				return true
			}
		}
	}
	return false
}

// member returns the schema of a property, or of the entries of an array for
// the entry token, and nil when the node has none.
func member(object *ecma.Object, token string) any {
	if token == itemsToken {
		return object.Values["items"]
	}
	properties, _ := object.Values["properties"].(*ecma.Object)
	if properties == nil {
		return nil
	}
	return properties.Values[token]
}

// isAbsent reports a property schema that is the absent definition of the
// shared schema: it states that the key must be left out.
func isAbsent(property any) bool {
	object, isSchema := property.(*ecma.Object)
	if !isSchema {
		return false
	}
	ref, isRef := object.Values["$ref"].(string)
	match := refPattern.FindStringSubmatch(ref)
	return isRef && match != nil && match[refPattern.SubexpIndex("name")] == "absent"
}
