package oshosttest

import (
	"errors"
	"io"
	"io/fs"
)

// ErrInjected is the error FailOn injects.
var ErrInjected = errors.New("injected")

// Faulty fails the file operations that Fail names, and passes the rest to the
// fake. An operation is lstat, readdir, read, write, mkdir, lock, rename or removeall,
// with the path it changes.
type Faulty struct {
	*Fake
	Fail func(op, path string) error
}

func (f Faulty) check(op, path string) error {
	if f.Fail == nil {
		return nil
	}
	return f.Fail(op, path)
}

// Lstat fails when Fail names it, and else reaches the fake.
func (f Faulty) Lstat(p string) (fs.FileInfo, error) {
	if err := f.check("lstat", p); err != nil {
		return nil, err
	}
	return f.Fake.Lstat(p)
}

// ReadDir fails when Fail names it, and else reaches the fake.
func (f Faulty) ReadDir(p string) ([]fs.DirEntry, error) {
	if err := f.check("readdir", p); err != nil {
		return nil, err
	}
	return f.Fake.ReadDir(p)
}

// ReadFile fails when Fail names it, and else reaches the fake.
func (f Faulty) ReadFile(p string) ([]byte, error) {
	if err := f.check("read", p); err != nil {
		return nil, err
	}
	return f.Fake.ReadFile(p)
}

// WriteFile fails when Fail names it, and else reaches the fake.
func (f Faulty) WriteFile(p string, data []byte, perm fs.FileMode) error {
	if err := f.check("write", p); err != nil {
		return err
	}
	return f.Fake.WriteFile(p, data, perm)
}

// MkdirAll fails when Fail names it, and else reaches the fake.
func (f Faulty) MkdirAll(p string, perm fs.FileMode) error {
	if err := f.check("mkdir", p); err != nil {
		return err
	}
	return f.Fake.MkdirAll(p, perm)
}

// LockFile fails when Fail names it, and else reaches the fake.
func (f Faulty) LockFile(p string) (io.Closer, error) {
	if err := f.check("lock", p); err != nil {
		return nil, err
	}
	return f.Fake.LockFile(p)
}

// Rename fails when Fail names it, and else reaches the fake.
func (f Faulty) Rename(oldPath, newPath string) error {
	if err := f.check("rename", newPath); err != nil {
		return err
	}
	return f.Fake.Rename(oldPath, newPath)
}

// RemoveAll fails when Fail names it, and else reaches the fake.
func (f Faulty) RemoveAll(p string) error {
	if err := f.check("removeall", p); err != nil {
		return err
	}
	return f.Fake.RemoveAll(p)
}

// FailOn fails every operation of one name with ErrInjected.
func FailOn(op string) func(op, path string) error {
	return func(got, _ string) error {
		if got == op {
			return ErrInjected
		}
		return nil
	}
}
