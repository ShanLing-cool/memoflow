package service_test

import (
	"testing"

	"memoflow/internal/model"
	"memoflow/internal/service"
	"memoflow/internal/store"
)

func newTestService(t *testing.T) (*service.Service, *store.Store) {
	t.Helper()
	st, err := store.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	svc, err := service.NewService(st)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	return svc, st
}

func TestCreateMemoSubtaskAndTagExtraction(t *testing.T) {
	svc, _ := newTestService(t)

	memo, err := svc.CreateMemo(model.CreateMemoInput{
		MemoContent: "核对脚本 #数据库 #上线\n- [ ] 检查字段\n- [x] 跑校验\n- [ ]   \n补充说明",
		CategoryID:  "cat_work",
		TodoFlag:    true,
		DueDate:     "2026-12-26",
		Subtasks:    []string{"手填子任务"},
	})
	if err != nil {
		t.Fatalf("CreateMemo failed: %v", err)
	}

	expectedBody := "核对脚本 #数据库 #上线\n补充说明"
	if memo.MemoContent != expectedBody {
		t.Fatalf("expected body %q, got %q", expectedBody, memo.MemoContent)
	}
	if len(memo.Subtasks) != 3 {
		t.Fatalf("expected 3 subtasks (2 extracted + 1 explicit), got %d: %+v", len(memo.Subtasks), memo.Subtasks)
	}
	if memo.Subtasks[0].SubtaskText != "检查字段" || memo.Subtasks[0].DoneFlag {
		t.Fatalf("unexpected subtask[0]: %+v", memo.Subtasks[0])
	}
	if memo.Subtasks[1].SubtaskText != "跑校验" || !memo.Subtasks[1].DoneFlag {
		t.Fatalf("unexpected subtask[1]: %+v", memo.Subtasks[1])
	}
	if memo.Subtasks[2].SubtaskText != "手填子任务" || memo.Subtasks[2].DoneFlag {
		t.Fatalf("unexpected subtask[2]: %+v", memo.Subtasks[2])
	}
	if len(memo.Tags) != 2 || memo.Tags[0] != "#数据库" || memo.Tags[1] != "#上线" {
		t.Fatalf("unexpected tags: %+v", memo.Tags)
	}
	if len(memo.Transitions) != 1 || memo.Transitions[0].ToLabel != "待处理" {
		t.Fatalf("unexpected initial transitions: %+v", memo.Transitions)
	}

	// All-subtask memo (empty body after extraction) must succeed
	subOnly, err := svc.CreateMemo(model.CreateMemoInput{
		MemoContent: "- [ ] 只有子任务",
		CategoryID:  "cat_work",
		TodoFlag:    true,
	})
	if err != nil {
		t.Fatalf("all-subtask CreateMemo failed: %v", err)
	}
	if subOnly.MemoContent != "" || len(subOnly.Subtasks) != 1 {
		t.Fatalf("unexpected all-subtask memo: %+v", subOnly)
	}

	// UpdateMemo must NOT re-extract or duplicate subtasks
	updated, err := svc.UpdateMemo(model.UpdateMemoInput{
		MemoID:      memo.MemoID,
		MemoContent: memo.MemoContent + "\n- [ ] 正文里保留的示例文本",
		CategoryID:  memo.CategoryID,
		TodoFlag:    true,
		StatusID:    memo.StatusID,
		DueDate:     memo.DueDate,
		Subtasks:    memo.Subtasks,
	})
	if err != nil {
		t.Fatalf("UpdateMemo failed: %v", err)
	}
	if len(updated.Subtasks) != 3 {
		t.Fatalf("UpdateMemo must not duplicate subtasks, got %d", len(updated.Subtasks))
	}
}

func TestStatusTransitionAndCompletedTime(t *testing.T) {
	svc, _ := newTestService(t)
	memo, err := svc.CreateMemo(model.CreateMemoInput{
		MemoContent: "流转测试",
		CategoryID:  "cat_work",
		TodoFlag:    true,
	})
	if err != nil {
		t.Fatalf("CreateMemo failed: %v", err)
	}

	m1, err := svc.TransitionMemoStatus(memo.MemoID, "st_doing")
	if err != nil {
		t.Fatalf("transition to doing failed: %v", err)
	}
	if m1.StatusID != "st_doing" || m1.CompletedTime != "" || len(m1.Transitions) != 2 {
		t.Fatalf("unexpected doing state: %+v", m1)
	}

	m2, err := svc.TransitionMemoStatus(memo.MemoID, "st_done")
	if err != nil {
		t.Fatalf("transition to done failed: %v", err)
	}
	if m2.CompletedTime == "" || len(m2.Transitions) != 3 {
		t.Fatalf("expected completed_time set on terminal status, got %+v", m2)
	}

	// Re-open clears completed_time
	m3, err := svc.TransitionMemoStatus(memo.MemoID, "st_doing")
	if err != nil {
		t.Fatalf("reopen failed: %v", err)
	}
	if m3.CompletedTime != "" || len(m3.Transitions) != 4 {
		t.Fatalf("expected completed_time cleared on reopen, got %+v", m3)
	}
}

func TestArchiveSoftDeleteRestoreAndEmptyTrash(t *testing.T) {
	svc, _ := newTestService(t)
	memo, _ := svc.CreateMemo(model.CreateMemoInput{
		MemoContent: "测试归档与删除",
		CategoryID:  "cat_work",
		TodoFlag:    false,
	})

	archived, err := svc.SetArchived(memo.MemoID, true)
	if err != nil || !archived.ArchivedFlag {
		t.Fatalf("SetArchived(true) failed: %v, %+v", err, archived)
	}

	if err := svc.SoftDeleteMemo(memo.MemoID); err != nil {
		t.Fatalf("SoftDeleteMemo failed: %v", err)
	}
	restored, err := svc.RestoreMemo(memo.MemoID)
	if err != nil || restored.Deleted != 0 {
		t.Fatalf("RestoreMemo failed: %v, %+v", err, restored)
	}

	if err := svc.SoftDeleteMemo(memo.MemoID); err != nil {
		t.Fatalf("SoftDeleteMemo(2) failed: %v", err)
	}
	removed, err := svc.EmptyTrash()
	if err != nil || removed != 1 {
		t.Fatalf("expected EmptyTrash to remove 1, got %d (err=%v)", removed, err)
	}
}

func TestCategoryAndStatusDeletionInvariants(t *testing.T) {
	svc, _ := newTestService(t)

	// Create archived and trashed memos inside cat_life, plus active memo in st_waiting
	m1, _ := svc.CreateMemo(model.CreateMemoInput{MemoContent: "归档测试", CategoryID: "cat_life", TodoFlag: true})
	_, _ = svc.SetArchived(m1.MemoID, true)
	m2, _ := svc.CreateMemo(model.CreateMemoInput{MemoContent: "回收站测试", CategoryID: "cat_life", TodoFlag: true})
	_, _ = svc.TransitionMemoStatus(m2.MemoID, "st_waiting")
	_ = svc.SoftDeleteMemo(m2.MemoID)

	// Delete cat_life -> memos must be reassigned to cat_work (first remaining)
	if err := svc.DeleteCategory("cat_life"); err != nil {
		t.Fatalf("DeleteCategory(cat_life) failed: %v", err)
	}
	data, _, _ := svc.GetBootstrap()
	for _, m := range data.Memos {
		if m.CategoryID == "cat_life" {
			t.Fatalf("memo %s still references deleted category cat_life", m.MemoID)
		}
	}

	// Delete remaining categories down to 1, then deleting the last must fail
	_ = svc.DeleteCategory("cat_release")
	_ = svc.DeleteCategory("cat_idea")
	if err := svc.DeleteCategory("cat_work"); err == nil {
		t.Fatalf("expected error when deleting the last remaining category")
	}

	// Delete st_waiting -> m2 reassigned to st_todo, transition text preserved
	if err := svc.DeleteStatus("st_waiting"); err != nil {
		t.Fatalf("DeleteStatus(st_waiting) failed: %v", err)
	}
	data, _, _ = svc.GetBootstrap()
	for _, m := range data.Memos {
		if m.MemoID == m2.MemoID {
			if m.StatusID != "st_todo" {
				t.Fatalf("expected reassigned status st_todo, got %s", m.StatusID)
			}
			foundSnapshot := false
			for _, tr := range m.Transitions {
				if tr.ToLabel == "等待确认" {
					foundSnapshot = true
				}
			}
			if !foundSnapshot {
				t.Fatalf("expected historical transition snapshot '等待确认' preserved")
			}
		}
	}

	// Deleting the only terminal status must fail
	if err := svc.DeleteStatus("st_done"); err == nil {
		t.Fatalf("expected error when deleting the last terminal status")
	}

	// Deleting down to 1 active status, then deleting the last active status must fail
	_ = svc.DeleteStatus("st_doing")
	if err := svc.DeleteStatus("st_todo"); err == nil {
		t.Fatalf("expected error when deleting the last active status")
	}
}

func TestExportAndImportBackup(t *testing.T) {
	svc, _ := newTestService(t)
	created, _ := svc.CreateMemo(model.CreateMemoInput{
		MemoContent: "重要备份内容 #备份",
		CategoryID:  "cat_work",
		TodoFlag:    true,
	})

	exported, err := svc.ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	// Mutate state
	_ = svc.HardDeleteMemo(created.MemoID)

	// Invalid JSON must be rejected without mutating state
	if _, err := svc.ImportJSON([]byte(`{"bad":true}`)); err == nil {
		t.Fatalf("expected error importing invalid backup")
	}

	// Valid import restores created memo
	restoredData, err := svc.ImportJSON(exported)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}
	found := false
	for _, m := range restoredData.Memos {
		if m.MemoID == created.MemoID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected memo %s restored after ImportJSON", created.MemoID)
	}
}

func TestImportJSONNormalizesNilMemoSlices(t *testing.T) {
	svc, _ := newTestService(t)
	raw := []byte(`{
  "schema_version": 1,
  "categories": [{"category_id":"cat_work","category_name":"工作","category_icon":"code","category_color":"blue","default_todo_flag":true,"sort_order":1,"create_time":"2026-12-25 10:00:00"}],
  "statuses": [
    {"status_id":"st_todo","status_label":"待处理","status_color":"blue","terminal_flag":false,"sort_order":1},
    {"status_id":"st_done","status_label":"已完成","status_color":"teal","terminal_flag":true,"sort_order":2}
  ],
  "memos": [{"memo_id":"m_imp","memo_content":"导入空字段","category_id":"cat_work","todo_flag":true,"status_id":"st_todo"}]
}`)
	imported, err := svc.ImportJSON(raw)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}
	if len(imported.Memos) != 1 {
		t.Fatalf("expected 1 memo, got %d", len(imported.Memos))
	}
	m := imported.Memos[0]
	if m.Tags == nil || m.Subtasks == nil || m.Transitions == nil {
		t.Fatalf("expected imported memo slices non-nil: tags=%#v subtasks=%#v transitions=%#v", m.Tags, m.Subtasks, m.Transitions)
	}
}
