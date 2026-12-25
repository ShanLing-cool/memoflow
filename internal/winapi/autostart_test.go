package winapi_test

import (
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
	"memoflow/internal/winapi"
)

func TestAutostartRegistryRoundTrip(t *testing.T) {
	const testSubkey = `Software\MemoFlowTest_Run`
	const valueName = "MemoFlowTest"
	t.Cleanup(func() {
		_ = registry.DeleteKey(registry.CURRENT_USER, testSubkey)
	})

	exePath := `C:\Users\Demo\AppData\Local\MemoFlow\MemoFlow.exe`
	if err := winapi.SetAutostart(testSubkey, valueName, exePath, true); err != nil {
		t.Fatalf("SetAutostart(true) failed: %v", err)
	}

	enabled, cmd, err := winapi.GetAutostartStatus(testSubkey, valueName)
	if err != nil {
		t.Fatalf("GetAutostartStatus failed: %v", err)
	}
	if !enabled || !strings.Contains(cmd, "--minimized") || !strings.Contains(cmd, exePath) {
		t.Fatalf("unexpected autostart status: enabled=%v cmd=%q", enabled, cmd)
	}

	if err := winapi.SetAutostart(testSubkey, valueName, exePath, false); err != nil {
		t.Fatalf("SetAutostart(false) failed: %v", err)
	}
	enabledAfter, _, err := winapi.GetAutostartStatus(testSubkey, valueName)
	if err != nil {
		t.Fatalf("GetAutostartStatus after disable failed: %v", err)
	}
	if enabledAfter {
		t.Fatalf("expected autostart disabled after SetAutostart(false)")
	}
}
