package store_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"memoflow/internal/model"
	"memoflow/internal/store"
)

func TestStoreInitialSeed(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	data, err := st.LoadData()
	if err != nil {
		t.Fatalf("LoadData failed: %v", err)
	}
	if data.SchemaVersion != 1 {
		t.Fatalf("expected schema_version 1, got %d", data.SchemaVersion)
	}
	if len(data.Categories) != 4 {
		t.Fatalf("expected 4 default categories, got %d", len(data.Categories))
	}
	if len(data.Statuses) != 4 {
		t.Fatalf("expected 4 default statuses, got %d", len(data.Statuses))
	}
	terminalCount := 0
	for _, s := range data.Statuses {
		if s.TerminalFlag {
			terminalCount++
		}
	}
	if terminalCount != 1 {
		t.Fatalf("expected 1 terminal status in default seed, got %d", terminalCount)
	}
	if len(data.Memos) != 2 {
		t.Fatalf("expected 2 onboarding memos in default seed, got %d", len(data.Memos))
	}
	if _, err := os.Stat(filepath.Join(dir, "data.json")); err != nil {
		t.Fatalf("expected data.json to be persisted on disk: %v", err)
	}
}

func TestStoreAtomicSaveCreatesBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	data, err := st.LoadData()
	if err != nil {
		t.Fatalf("LoadData failed: %v", err)
	}
	origCount := len(data.Memos)

	data.Memos = append(data.Memos, model.Memo{
		MemoID:      "memo_extra",
		MemoContent: "新增测试备忘",
		CategoryID:  data.Categories[0].CategoryID,
		CreateTime:  "2026-12-25 14:00:00",
		UpdateTime:  "2026-12-25 14:00:00",
	})
	if err := st.SaveData(data); err != nil {
		t.Fatalf("SaveData failed: %v", err)
	}

	// No leftover .tmp file
	if _, err := os.Stat(filepath.Join(dir, "data.json.tmp")); !os.IsNotExist(err) {
		t.Fatalf("expected no leftover data.json.tmp")
	}

	// Backup exists and holds previous memo count
	bakBytes, err := os.ReadFile(filepath.Join(dir, "data.json.bak"))
	if err != nil {
		t.Fatalf("expected data.json.bak to exist: %v", err)
	}
	var bakData model.AppData
	if err := json.Unmarshal(bakBytes, &bakData); err != nil {
		t.Fatalf("backup json invalid: %v", err)
	}
	if len(bakData.Memos) != origCount {
		t.Fatalf("expected backup to hold %d memos, got %d", origCount, len(bakData.Memos))
	}
}

func TestStoreCorruptDataFallsBackToBackup(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	data, _ := st.LoadData()
	data.Memos = append(data.Memos, model.Memo{
		MemoID:      "memo_saved_before_crash",
		MemoContent: "断电前的重要记录",
		CategoryID:  data.Categories[0].CategoryID,
		CreateTime:  "2026-12-25 14:01:00",
		UpdateTime:  "2026-12-25 14:01:00",
	})
	if err := st.SaveData(data); err != nil {
		t.Fatalf("first SaveData failed: %v", err)
	}
	// Save a second time so data.json.bak contains memo_saved_before_crash
	data.Memos = append(data.Memos, model.Memo{
		MemoID:      "memo_second",
		MemoContent: "第二条记录",
		CategoryID:  data.Categories[0].CategoryID,
		CreateTime:  "2026-12-25 14:02:00",
		UpdateTime:  "2026-12-25 14:02:00",
	})
	if err := st.SaveData(data); err != nil {
		t.Fatalf("second SaveData failed: %v", err)
	}

	// Simulate crash corruption of data.json
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte("{corrupt truncated"), 0o600); err != nil {
		t.Fatalf("corrupt write failed: %v", err)
	}

	st2, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore after corruption failed: %v", err)
	}
	recovered, err := st2.LoadData()
	if err != nil {
		t.Fatalf("LoadData after corruption failed: %v", err)
	}
	found := false
	for _, m := range recovered.Memos {
		if m.MemoID == "memo_saved_before_crash" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected backup memo_saved_before_crash to be recovered, got %d memos", len(recovered.Memos))
	}
}

func TestStoreSettingsDefaults(t *testing.T) {
	dir := t.TempDir()
	st, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	settings, err := st.LoadSettings()
	if err != nil {
		t.Fatalf("LoadSettings failed: %v", err)
	}
	if settings.Hotkey != "Alt+Space" {
		t.Fatalf("expected default hotkey Alt+Space, got %q", settings.Hotkey)
	}
	if !settings.HotkeyEnabledFlag {
		t.Fatalf("expected hotkey_enabled_flag true")
	}
	if !settings.CloseToTrayFlag {
		t.Fatalf("expected close_to_tray_flag true")
	}
	if settings.AutostartFlag {
		t.Fatalf("expected autostart_flag false by default")
	}
	if settings.ThemeMode != "system" {
		t.Fatalf("expected theme_mode system, got %q", settings.ThemeMode)
	}
}

func TestStoreNormalizesNilMemoSlices(t *testing.T) {
	dir := t.TempDir()
	raw := `{
  "schema_version": 1,
  "categories": [{"category_id":"cat_work","category_name":"工作","category_icon":"code","category_color":"blue","default_todo_flag":true,"sort_order":1,"create_time":"2026-12-25 10:00:00"}],
  "statuses": [
    {"status_id":"st_todo","status_label":"待处理","status_color":"blue","terminal_flag":false,"sort_order":1},
    {"status_id":"st_done","status_label":"已完成","status_color":"teal","terminal_flag":true,"sort_order":2}
  ],
  "memos": [{
    "memo_id":"m_nil",
    "memo_content":"测试空数组字段",
    "category_id":"cat_work",
    "todo_flag":true,
    "status_id":"st_todo",
    "tags": null,
    "subtasks": null,
    "transitions": null
  }]
}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(raw), 0o600); err != nil {
		t.Fatalf("write data.json failed: %v", err)
	}
	st, err := store.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	data, err := st.LoadData()
	if err != nil {
		t.Fatalf("LoadData failed: %v", err)
	}
	if len(data.Memos) != 1 {
		t.Fatalf("expected 1 memo, got %d", len(data.Memos))
	}
	m := data.Memos[0]
	if m.Tags == nil || m.Subtasks == nil || m.Transitions == nil {
		t.Fatalf("expected nil slices normalized to non-nil empty slices: tags=%#v subtasks=%#v transitions=%#v", m.Tags, m.Subtasks, m.Transitions)
	}
}
