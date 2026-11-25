// Package pointer builds the JSON Pointers that locate a value in a document,
// so a finding can name the line the value starts on.
package pointer

import (
	"strconv"
	"strings"
)

// Segment escapes a key for a JSON Pointer.
func Segment(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

// Key appends an object key to a pointer.
func Key(base, key string) string { return base + "/" + Segment(key) }

// Index appends an array index to a pointer.
func Index(base string, index int) string { return base + "/" + strconv.Itoa(index) }
