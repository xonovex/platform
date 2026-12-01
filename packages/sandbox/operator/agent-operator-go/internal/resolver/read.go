package resolver

import "fmt"

// ReferenceReadError distinguishes a failed object lookup from invalid configuration.
type ReferenceReadError struct {
	Reference string
	Err       error
}

func (e *ReferenceReadError) Error() string { return fmt.Sprintf("read %s: %v", e.Reference, e.Err) }
func (e *ReferenceReadError) Unwrap() error { return e.Err }
