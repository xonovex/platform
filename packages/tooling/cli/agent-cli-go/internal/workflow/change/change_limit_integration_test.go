//go:build integration && unix

package change

import (
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// TestAtTheDescriptorLimitAFamilyOfTwentyBundlesIsStillFollowed lowers the
// descriptor limit of the test process below what a watch of the family
// takes on macOS, where the watching adapter opens a descriptor for each
// watched directory and file, so watching fails there and polling reports the
// changes. On Linux one descriptor serves every watch, so watching goes on.
func TestAtTheDescriptorLimitAFamilyOfTwentyBundlesIsStillFollowed(t *testing.T) {
	root := family(t)
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		t.Fatal(err)
	}
	lowered := limit
	lowered.Cur = 64
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &lowered); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
			t.Error(err)
		}
	})
	calls, log := detectOnTheHost(t, runtime.GOOS, root)
	if fellBack := strings.Contains(log.String(), "polling instead"); fellBack != (runtime.GOOS == "darwin") {
		t.Errorf("on %s, fell back to polling: %v, log %q", runtime.GOOS, fellBack, log)
	}
	t.Logf("log %q", log)
	changesInAFamilyAreReported(t, root, calls)
}
