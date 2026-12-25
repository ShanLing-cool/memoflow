package main

import (
	"os"
	"strings"
	"testing"
)

func TestWindowToggleDecisions(t *testing.T) {
	// Critical #2: Tray click steals foreground, so tray toggle must hide whenever window is visible & not minimized
	if got := shouldShowOnTrayToggle(false, false); got {
		t.Fatalf("tray toggle on visible non-minimized window must HIDE (shouldShow=false), got true")
	}
	if got := shouldShowOnTrayToggle(true, false); !got {
		t.Fatalf("tray toggle on hidden window must SHOW, got false")
	}
	if got := shouldShowOnTrayToggle(false, true); !got {
		t.Fatalf("tray toggle on minimized window must SHOW, got false")
	}

	// Hotkey toggle must raise window if it is visible but obscured (not foreground)
	if got := shouldShowOnHotkeyToggle(false, false, false); !got {
		t.Fatalf("hotkey toggle on obscured window must SHOW/FOCUS, got false")
	}
	if got := shouldShowOnHotkeyToggle(false, false, true); got {
		t.Fatalf("hotkey toggle on visible foreground window must HIDE, got true")
	}
}

func TestBeforeCloseDoesNotTrapWithoutTray(t *testing.T) {
	// Important #7: if tray failed to initialize, closing must NOT hide window
	if shouldHideOnClose(false, true, false) {
		t.Fatalf("must not hide window on close when tray is unavailable")
	}
	if !shouldHideOnClose(false, true, true) {
		t.Fatalf("expected hide on close when closeToTray=true and tray is available")
	}
	if shouldHideOnClose(true, true, true) {
		t.Fatalf("must not prevent close when quitting=true")
	}
}

func TestNSISProjectConfigSafety(t *testing.T) {
	raw, err := os.ReadFile("build/windows/installer/project.nsi")
	if err != nil {
		t.Fatalf("failed to read project.nsi: %v", err)
	}
	nsi := string(raw)

	// Critical #1: must define WAILS_INSTALL_SCOPE "user" so uninstall registers under HKCU
	if !strings.Contains(nsi, `!define WAILS_INSTALL_SCOPE "user"`) {
		t.Fatalf("project.nsi missing !define WAILS_INSTALL_SCOPE \"user\"")
	}
	// Critical #3: must not recursively wipe arbitrary $INSTDIR
	if strings.Contains(nsi, "RMDir /r $INSTDIR") {
		t.Fatalf("project.nsi must not use unsafe RMDir /r $INSTDIR")
	}
	// Critical #3: uninstall must clean up HKCU autostart entry
	if !strings.Contains(nsi, `DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "MemoFlow"`) {
		t.Fatalf("project.nsi uninstall missing HKCU Run MemoFlow cleanup")
	}
	// Critical #3: must stop running MemoFlow.exe before install/uninstall
	if !strings.Contains(nsi, "taskkill") {
		t.Fatalf("project.nsi must stop running MemoFlow.exe before install/uninstall")
	}
}
