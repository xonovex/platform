package oshosttest

import (
	"errors"
	"testing"
)

func fileOperations(f Faulty) map[string]func() error {
	return map[string]func() error{
		"lock": func() error {
			lock, err := f.LockFile("/d/lock")
			if err != nil {
				return err
			}
			return lock.Close()
		},
		"lstat":     func() error { _, err := f.Lstat("/d/a"); return err },
		"readdir":   func() error { _, err := f.ReadDir("/d"); return err },
		"read":      func() error { _, err := f.ReadFile("/d/a"); return err },
		"write":     func() error { return f.WriteFile("/d/b", []byte("b"), 0o644) },
		"mkdir":     func() error { return f.MkdirAll("/d/sub", 0o755) },
		"rename":    func() error { return f.Rename("/d/a", "/d/c") },
		"removeall": func() error { return f.RemoveAll("/d/sub") },
	}
}

func TestFaultyFailsOnlyTheNamedOperation(t *testing.T) {
	for op := range fileOperations(Faulty{}) {
		newFake := func() *Fake { return New().AddFile("/d/a", "a", 0o644) }
		for other := range fileOperations(Faulty{}) {
			err := fileOperations(Faulty{newFake(), FailOn(op)})[other]()
			if other == op && !errors.Is(err, ErrInjected) {
				t.Errorf("%s failing: %s error = %v", op, other, err)
			}
			if other != op && errors.Is(err, ErrInjected) {
				t.Errorf("%s failing: %s failed too", op, other)
			}
		}
	}
}

func TestFaultyWithoutAFaultReachesTheFake(t *testing.T) {
	for op := range fileOperations(Faulty{}) {
		if err := fileOperations(Faulty{Fake: New().AddFile("/d/a", "a", 0o644)})[op](); err != nil {
			t.Errorf("%s error = %v", op, err)
		}
	}
}
