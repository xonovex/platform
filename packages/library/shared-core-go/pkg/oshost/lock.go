package oshost

import (
	"errors"
	"io"
	"os"
)

// LockFile acquires an exclusive cross-process lock. The file stays in place
// so every opener locks the same file, and the OS releases the lock on close.
func (System) LockFile(path string) (io.Closer, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(file); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}
