// Package pathutil compares filesystem paths consistently across the app.
package pathutil

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Equal reports whether a and b refer to the same path after Abs and Clean.
// On Windows the comparison is case-insensitive; on other GOOS it is case-sensitive.
func Equal(a, b string) bool {
	return equal(a, b, runtime.GOOS)
}

// EqualGOOS is like Equal but uses an explicit GOOS string (for unit tests).
//
// Note: filepath.Clean and filepath.Abs still follow the host GOOS, so passing
// goos "windows" on a non-Windows host does not fully emulate Windows path
// normalization; case-fold semantics are what is under test there.
func EqualGOOS(a, b, goos string) bool {
	return equal(a, b, goos)
}

func equal(a, b, goos string) bool {
	a = absClean(a)
	b = absClean(b)
	if goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func absClean(p string) string {
	p = filepath.Clean(p)
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}
