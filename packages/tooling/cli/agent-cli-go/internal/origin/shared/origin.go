// Package shared is the origin axis core: where a plugin or a marketplace comes
// from. An Origin makes a source available as a directory. The core names no
// concrete origin (a directory or a git repository).
package shared

import (
	"fmt"
	"sort"
	"strings"
)

// Checkout is a source made available as a directory.
type Checkout struct {
	// Dir is the absolute directory that holds the source.
	Dir string
	// Source names the source as the lock file records it: an absolute path, or
	// the URL of a repository with its reference.
	Source string
	// Resolved names the exact revision of the source, empty for a directory.
	Resolved string
	// Release removes what Fetch created. It is never nil.
	Release func()
}

// Origin is one way a source reaches the machine.
type Origin interface {
	// Accepts reports whether spec names a source of this origin.
	Accepts(spec string) bool
	// Fetch makes the source available as a directory.
	Fetch(spec string) (Checkout, error)
}

// Registry maps the name of each origin to its implementation.
type Registry map[string]Origin

// Select returns the origin that accepts spec. It fails closed when none does,
// and when more than one does, because the spec would then name two sources.
func (r Registry) Select(spec string) (Origin, error) {
	names := make([]string, 0, len(r))
	for name := range r {
		names = append(names, name)
	}
	sort.Strings(names)
	var accepted []string
	for _, name := range names {
		if r[name].Accepts(spec) {
			accepted = append(accepted, name)
		}
	}
	switch len(accepted) {
	case 0:
		return nil, fmt.Errorf("source %q is neither an existing directory nor a repository URL (https://, ssh://, file:// or user@host:path, with an optional #branch-or-tag)", spec)
	case 1:
		return r[accepted[0]], nil
	}
	return nil, fmt.Errorf("source %q is ambiguous: %s all accept it", spec, strings.Join(accepted, ", "))
}
