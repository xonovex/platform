//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package oshost

import (
	"errors"
	"os"
	"syscall"
)

func lockFile(file *os.File) error {
	fd := int(file.Fd())
	for {
		err := syscall.Flock(fd, syscall.LOCK_EX)
		if !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
