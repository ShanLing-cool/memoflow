package winapi_test

import (
	"testing"

	"memoflow/internal/winapi"
)

func TestParseHotkeyValid(t *testing.T) {
	cases := []struct {
		in   string
		norm string
		mods uint32
		vk   uint32
	}{
		{"Alt+Space", "Alt+Space", winapi.ModAlt | winapi.ModNoRepeat, 0x20},
		{"ctrl+shift+m", "Ctrl+Shift+M", winapi.ModControl | winapi.ModShift | winapi.ModNoRepeat, 'M'},
		{"Ctrl+Alt+F2", "Ctrl+Alt+F2", winapi.ModControl | winapi.ModAlt | winapi.ModNoRepeat, 0x71},
	}

	for _, tc := range cases {
		mods, vk, norm, err := winapi.ParseHotkey(tc.in)
		if err != nil {
			t.Fatalf("ParseHotkey(%q) unexpected err: %v", tc.in, err)
		}
		if norm != tc.norm || mods != tc.mods || vk != tc.vk {
			t.Fatalf("ParseHotkey(%q) = (mods=%x vk=%x norm=%q), want (mods=%x vk=%x norm=%q)",
				tc.in, mods, vk, norm, tc.mods, tc.vk, tc.norm)
		}
	}
}

func TestParseHotkeyRejectsNoModifierOrInvalid(t *testing.T) {
	invalid := []string{"Space", "A", "", "Ctrl+", "Ctrl+UnknownKey", "Alt+Ctrl"}
	for _, spec := range invalid {
		if _, _, _, err := winapi.ParseHotkey(spec); err == nil {
			t.Fatalf("expected ParseHotkey(%q) to fail, but succeeded", spec)
		}
	}
}

func TestHotkeyManagerRegisterRebindAndClose(t *testing.T) {
	mgr := winapi.NewHotkeyManager(func() {})
	defer mgr.Close()

	if err := mgr.Register("Ctrl+Alt+Shift+F11"); err != nil {
		t.Fatalf("initial Register failed: %v", err)
	}
	if err := mgr.Register("Ctrl+Alt+Shift+F12"); err != nil {
		t.Fatalf("rebind Register failed: %v", err)
	}
	if err := mgr.Unregister(); err != nil {
		t.Fatalf("Unregister failed: %v", err)
	}
}
