// Package change is the port through which the workflow core learns that a
// file under a bundle or family directory changed, and the rules that choose
// how changes are detected on each platform. It names no detection technology:
// the adapters live in its subpackages, and ForPlatform chooses among the
// adapters it is given.
package change

import (
	"context"

	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/logging"
)

// Detector detects the changes of the entries under one directory tree.
type Detector interface {
	// Detect watches the tree under root until ctx ends, and then returns nil.
	// It calls changed once when it begins to detect, and again after each
	// later change of an entry under root, so a caller that reads the tree on
	// every call sees every change. It returns an error when it cannot detect
	// changes any more.
	Detect(ctx context.Context, root string, changed func()) error
}

// Fallback detects with Primary and, when Primary fails, warns on Log and
// detects with Secondary. The first call of Secondary reports a change that
// Primary missed while it failed.
type Fallback struct {
	Primary   Detector
	Secondary Detector
	Log       logging.Logger
}

// Detect implements Detector.
func (f Fallback) Detect(ctx context.Context, root string, changed func()) error {
	err := f.Primary.Detect(ctx, root, changed)
	if err == nil || ctx.Err() != nil {
		return nil
	}
	f.Log.Warning("Watching " + root + " for changes failed, polling instead: " + err.Error())
	return f.Secondary.Detect(ctx, root, changed)
}

// ForPlatform returns the detector for the operating system platform, a GOOS
// name: polling alone on Windows, and elsewhere watching that falls back to
// polling. Windows does not watch because the watching adapter is proven by
// tests on Linux and macOS only.
func ForPlatform(platform string, watching, polling Detector, log logging.Logger) Detector {
	if platform == "windows" {
		return polling
	}
	return Fallback{Primary: watching, Secondary: polling, Log: log}
}
