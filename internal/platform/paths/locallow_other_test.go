//go:build !windows

package paths

import "testing"

func TestUnityTempDir_unsupportedOffWindows(t *testing.T) {
	if _, err := LocalAppDataLowDir(); err == nil {
		t.Fatal("expected error off Windows")
	}
	if _, err := UnityTempDir(); err == nil {
		t.Fatal("expected error off Windows")
	}
}
