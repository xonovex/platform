package oshost

import (
	"os"
	"syscall"
	"unsafe"
)

func lockFile(file *os.File) error {
	const exclusiveLock = 0x2
	lock := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	var offset syscall.Overlapped
	result, _, err := lock.Call(file.Fd(), exclusiveLock, 0, 1, 0, uintptr(unsafe.Pointer(&offset)))
	if result == 0 {
		return err
	}
	return nil
}
