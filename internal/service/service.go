package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"memoflow/internal/model"
	"memoflow/internal/store"
)

var (
	tagPattern      = regexp.MustCompile(`#[^\s#]+`)
	checkboxPattern = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s*(.*)$`)
)

type Service struct {
	mu    sync.Mutex
	store *store.Store
}

func NewService(st *store.Store) (*Service, error) {
	if st == nil {
		return nil, errors.New("store 不能为空")
	}
	return &Service{store: st}, nil
}

func nowTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func newID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b))
}

func extractTags(text string) []string {
	matches := tagPattern.FindAllString(text, -1)
	if len(matches) == 0 {
		return []string{}
	}
	seen := make(map[string]struct{}, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		out = append(out, m)
	}
	return out
}

func extractSubtasksFromContent(rawContent string, explicitSubtasks []string) (string, []model.Subtask) {
	lines := strings.Split(strings.ReplaceAll(rawContent, "\r\n", "\n"), "\n")
	bodyLines := make([]string, 0, len(lines))
	subtasks := make([]model.Subtask, 0, len(explicitSubtasks))

	for _, line := range lines {
		m := checkboxPattern.FindStringSubmatch(line)
		if m != nil {
			txt := strings.TrimSpace(m[2])
			if txt != "" {
				subtasks = append(subtasks, model.Subtask{
					SubtaskID:   newID("sub"),
					SubtaskText: txt,
					DoneFlag:    m[1] == "x" || m[1] == "X",
				})
			}
			continue
		}
		bodyLines = append(bodyLines, line)
	}

	for _, s := range explicitSubtasks {
		txt := strings.TrimSpace(s)
		if txt == "" {
			continue
		}
		subtasks = append(subtasks, model.Subtask{
			SubtaskID:   newID("sub"),
			SubtaskText: txt,
			DoneFlag:    false,
		})
	}

	body := strings.TrimSpace(strings.Join(bodyLines, "\n"))
	return body, subtasks
}

func findFirstActiveStatus(statuses []model.StatusNode) (model.StatusNode, bool) {
	for _, st := range statuses {
		if !st.TerminalFlag {
			return st, true
		}
	}
	if len(statuses) > 0 {
		return statuses[0], true
	}
	return model.StatusNode{}, false
}

func findStatusByID(statuses []model.StatusNode, id string) (model.StatusNode, bool) {
	for _, st := range statuses {
		if st.StatusID == id {
			return st, true
		}
	}
	return model.StatusNode{}, false
}

func hasCategory(categories []model.Category, id string) bool {
	for _, c := range categories {
		if c.CategoryID == id {
			return true
		}
	}
	return false
}

func (s *Service) GetBootstrap() (model.AppData, model.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.store.LoadData()
	if err != nil {
		return model.AppData{}, model.AppSettings{}, err
	}
	settings, err := s.store.LoadSettings()
	if err != nil {
		return model.AppData{}, model.AppSettings{}, err
	}
	return data, settings, nil
}

func (s *Service) CreateMemo(in model.CreateMemoInput) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}

	body, subtasks := extractSubtasksFromContent(in.MemoContent, in.Subtasks)
	if body == "" && len(subtasks) == 0 {
		return model.Memo{}, errors.New("内容不能为空")
	}

	catID := in.CategoryID
	if !hasCategory(data.Categories, catID) && len(data.Categories) > 0 {
		catID = data.Categories[0].CategoryID
	}

	nowStr := nowTimestamp()
	statusID := ""
	transitions := []model.TransitionLog{}
	dueDate := ""
	if in.TodoFlag {
		st, ok := findFirstActiveStatus(data.Statuses)
		if ok {
			statusID = st.StatusID
			transitions = append(transitions, model.TransitionLog{
				TransitionTime: nowStr,
				FromLabel:      "新建",
				ToLabel:        st.StatusLabel,
			})
		}
		dueDate = strings.TrimSpace(in.DueDate)
	}

	memo := model.Memo{
		MemoID:        newID("memo"),
		MemoContent:   body,
		CategoryID:    catID,
		TodoFlag:      in.TodoFlag,
		StatusID:      statusID,
		DueDate:       dueDate,
		Tags:          extractTags(body),
		Subtasks:      subtasks,
		Transitions:   transitions,
		ArchivedFlag:  false,
		Deleted:       0,
		CreateTime:    nowStr,
		UpdateTime:    nowStr,
		CompletedTime: "",
	}

	data.Memos = append([]model.Memo{memo}, data.Memos...)
	if err := s.store.SaveData(data); err != nil {
		return model.Memo{}, err
	}
	return memo, nil
}

func (s *Service) UpdateMemo(in model.UpdateMemoInput) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}

	idx := -1
	for i := range data.Memos {
		if data.Memos[i].MemoID == in.MemoID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return model.Memo{}, errors.New("未找到对应记录")
	}

	cleanBody := strings.TrimSpace(strings.ReplaceAll(in.MemoContent, "\r\n", "\n"))
	cleanSubs := make([]model.Subtask, 0, len(in.Subtasks))
	for _, sub := range in.Subtasks {
		txt := strings.TrimSpace(sub.SubtaskText)
		if txt == "" {
			continue
		}
		id := sub.SubtaskID
		if id == "" {
			id = newID("sub")
		}
		cleanSubs = append(cleanSubs, model.Subtask{
			SubtaskID:   id,
			SubtaskText: txt,
			DoneFlag:    sub.DoneFlag,
		})
	}
	if cleanBody == "" && len(cleanSubs) == 0 {
		return model.Memo{}, errors.New("内容与子任务不能同时为空")
	}

	memo := data.Memos[idx]
	nowStr := nowTimestamp()
	memo.MemoContent = cleanBody
	memo.Tags = extractTags(cleanBody)
	memo.Subtasks = cleanSubs
	if hasCategory(data.Categories, in.CategoryID) {
		memo.CategoryID = in.CategoryID
	}

	if in.TodoFlag {
		memo.DueDate = strings.TrimSpace(in.DueDate)
		targetStatus, ok := findStatusByID(data.Statuses, in.StatusID)
		if !ok {
			targetStatus, ok = findFirstActiveStatus(data.Statuses)
		}
		if ok {
			if !memo.TodoFlag {
				memo.Transitions = append(memo.Transitions, model.TransitionLog{
					TransitionTime: nowStr,
					FromLabel:      "纯备忘",
					ToLabel:        targetStatus.StatusLabel,
				})
			} else if memo.StatusID != targetStatus.StatusID {
				prevLabel := "未知状态"
				if prevSt, prevOk := findStatusByID(data.Statuses, memo.StatusID); prevOk {
					prevLabel = prevSt.StatusLabel
				}
				memo.Transitions = append(memo.Transitions, model.TransitionLog{
					TransitionTime: nowStr,
					FromLabel:      prevLabel,
					ToLabel:        targetStatus.StatusLabel,
				})
			}
			memo.StatusID = targetStatus.StatusID
			if targetStatus.TerminalFlag {
				if memo.CompletedTime == "" {
					memo.CompletedTime = nowStr
				}
			} else {
				memo.CompletedTime = ""
			}
		}
		memo.TodoFlag = true
	} else {
		memo.TodoFlag = false
		memo.StatusID = ""
		memo.DueDate = ""
		memo.CompletedTime = ""
	}

	memo.UpdateTime = nowStr
	data.Memos[idx] = memo
	if err := s.store.SaveData(data); err != nil {
		return model.Memo{}, err
	}
	return memo, nil
}

func (s *Service) TransitionMemoStatus(memoID, targetStatusID string) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}
	targetSt, ok := findStatusByID(data.Statuses, targetStatusID)
	if !ok {
		return model.Memo{}, errors.New("目标状态不存在")
	}

	for i := range data.Memos {
		if data.Memos[i].MemoID != memoID {
			continue
		}
		memo := data.Memos[i]
		if !memo.TodoFlag {
			return model.Memo{}, errors.New("该记录不是待办事项")
		}
		if memo.StatusID == targetSt.StatusID {
			return memo, nil
		}
		prevLabel := "未知状态"
		if prevSt, prevOk := findStatusByID(data.Statuses, memo.StatusID); prevOk {
			prevLabel = prevSt.StatusLabel
		}
		nowStr := nowTimestamp()
		memo.StatusID = targetSt.StatusID
		memo.UpdateTime = nowStr
		memo.Transitions = append(memo.Transitions, model.TransitionLog{
			TransitionTime: nowStr,
			FromLabel:      prevLabel,
			ToLabel:        targetSt.StatusLabel,
		})
		if targetSt.TerminalFlag {
			memo.CompletedTime = nowStr
		} else {
			memo.CompletedTime = ""
		}
		data.Memos[i] = memo
		if err := s.store.SaveData(data); err != nil {
			return model.Memo{}, err
		}
		return memo, nil
	}
	return model.Memo{}, errors.New("未找到对应记录")
}

func (s *Service) ToggleSubtask(memoID, subtaskID string) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}
	for i := range data.Memos {
		if data.Memos[i].MemoID != memoID {
			continue
		}
		found := false
		for j := range data.Memos[i].Subtasks {
			if data.Memos[i].Subtasks[j].SubtaskID == subtaskID {
				data.Memos[i].Subtasks[j].DoneFlag = !data.Memos[i].Subtasks[j].DoneFlag
				found = true
				break
			}
		}
		if !found {
			return model.Memo{}, errors.New("未找到对应子任务")
		}
		data.Memos[i].UpdateTime = nowTimestamp()
		if err := s.store.SaveData(data); err != nil {
			return model.Memo{}, err
		}
		return data.Memos[i], nil
	}
	return model.Memo{}, errors.New("未找到对应记录")
}

func (s *Service) ConvertToTodo(memoID, dueDate string) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}
	firstSt, ok := findFirstActiveStatus(data.Statuses)
	if !ok {
		return model.Memo{}, errors.New("暂无可用待办状态")
	}
	for i := range data.Memos {
		if data.Memos[i].MemoID != memoID {
			continue
		}
		nowStr := nowTimestamp()
		data.Memos[i].TodoFlag = true
		data.Memos[i].StatusID = firstSt.StatusID
		data.Memos[i].DueDate = strings.TrimSpace(dueDate)
		data.Memos[i].UpdateTime = nowStr
		data.Memos[i].Transitions = append(data.Memos[i].Transitions, model.TransitionLog{
			TransitionTime: nowStr,
			FromLabel:      "纯备忘",
			ToLabel:        firstSt.StatusLabel,
		})
		if err := s.store.SaveData(data); err != nil {
			return model.Memo{}, err
		}
		return data.Memos[i], nil
	}
	return model.Memo{}, errors.New("未找到对应记录")
}

func (s *Service) SetArchived(memoID string, archived bool) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}
	for i := range data.Memos {
		if data.Memos[i].MemoID != memoID {
			continue
		}
		data.Memos[i].ArchivedFlag = archived
		data.Memos[i].UpdateTime = nowTimestamp()
		if err := s.store.SaveData(data); err != nil {
			return model.Memo{}, err
		}
		return data.Memos[i], nil
	}
	return model.Memo{}, errors.New("未找到对应记录")
}

func (s *Service) SoftDeleteMemo(memoID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	for i := range data.Memos {
		if data.Memos[i].MemoID == memoID {
			data.Memos[i].Deleted = 1
			data.Memos[i].UpdateTime = nowTimestamp()
			return s.store.SaveData(data)
		}
	}
	return errors.New("未找到对应记录")
}

func (s *Service) RestoreMemo(memoID string) (model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return model.Memo{}, err
	}
	for i := range data.Memos {
		if data.Memos[i].MemoID == memoID {
			data.Memos[i].Deleted = 0
			data.Memos[i].UpdateTime = nowTimestamp()
			if err := s.store.SaveData(data); err != nil {
				return model.Memo{}, err
			}
			return data.Memos[i], nil
		}
	}
	return model.Memo{}, errors.New("未找到对应记录")
}

func (s *Service) HardDeleteMemo(memoID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	next := make([]model.Memo, 0, len(data.Memos))
	found := false
	for _, m := range data.Memos {
		if m.MemoID == memoID {
			found = true
			continue
		}
		next = append(next, m)
	}
	if !found {
		return errors.New("未找到对应记录")
	}
	data.Memos = next
	return s.store.SaveData(data)
}

func (s *Service) EmptyTrash() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return 0, err
	}
	kept := make([]model.Memo, 0, len(data.Memos))
	removed := 0
	for _, m := range data.Memos {
		if m.Deleted == 1 {
			removed++
			continue
		}
		kept = append(kept, m)
	}
	data.Memos = kept
	if err := s.store.SaveData(data); err != nil {
		return 0, err
	}
	return removed, nil
}

func (s *Service) SaveCategory(in model.CategoryInput) (model.Category, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	name := strings.TrimSpace(in.CategoryName)
	if name == "" {
		return model.Category{}, errors.New("分类名称不能为空")
	}
	icon := strings.TrimSpace(in.CategoryIcon)
	if icon == "" {
		icon = "tag"
	}
	color := strings.TrimSpace(in.CategoryColor)
	if color == "" {
		color = "blue"
	}

	data, err := s.store.LoadData()
	if err != nil {
		return model.Category{}, err
	}

	if in.CategoryID != "" {
		for i := range data.Categories {
			if data.Categories[i].CategoryID == in.CategoryID {
				data.Categories[i].CategoryName = name
				data.Categories[i].CategoryIcon = icon
				data.Categories[i].CategoryColor = color
				data.Categories[i].DefaultTodoFlag = in.DefaultTodoFlag
				if err := s.store.SaveData(data); err != nil {
					return model.Category{}, err
				}
				return data.Categories[i], nil
			}
		}
		return model.Category{}, errors.New("未找到要修改的分类")
	}

	cat := model.Category{
		CategoryID:      newID("cat"),
		CategoryName:    name,
		CategoryIcon:    icon,
		CategoryColor:   color,
		DefaultTodoFlag: in.DefaultTodoFlag,
		SortOrder:       len(data.Categories) + 1,
		CreateTime:      nowTimestamp(),
	}
	data.Categories = append(data.Categories, cat)
	if err := s.store.SaveData(data); err != nil {
		return model.Category{}, err
	}
	return cat, nil
}

func (s *Service) DeleteCategory(categoryID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	if len(data.Categories) <= 1 {
		return errors.New("至少需要保留 1 个分类")
	}

	remaining := make([]model.Category, 0, len(data.Categories)-1)
	found := false
	for _, c := range data.Categories {
		if c.CategoryID == categoryID {
			found = true
			continue
		}
		remaining = append(remaining, c)
	}
	if !found {
		return errors.New("分类不存在")
	}
	for i := range remaining {
		remaining[i].SortOrder = i + 1
	}

	fallbackID := remaining[0].CategoryID
	for i := range data.Memos {
		if data.Memos[i].CategoryID == categoryID {
			data.Memos[i].CategoryID = fallbackID
		}
	}
	data.Categories = remaining
	return s.store.SaveData(data)
}

func (s *Service) ReorderCategories(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	byID := make(map[string]model.Category, len(data.Categories))
	for _, c := range data.Categories {
		byID[c.CategoryID] = c
	}
	ordered := make([]model.Category, 0, len(data.Categories))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if c, ok := byID[id]; ok {
			ordered = append(ordered, c)
			seen[id] = struct{}{}
		}
	}
	for _, c := range data.Categories {
		if _, ok := seen[c.CategoryID]; !ok {
			ordered = append(ordered, c)
		}
	}
	for i := range ordered {
		ordered[i].SortOrder = i + 1
	}
	data.Categories = ordered
	return s.store.SaveData(data)
}

func (s *Service) SaveStatus(in model.StatusInput) (model.StatusNode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	label := strings.TrimSpace(in.StatusLabel)
	if label == "" {
		return model.StatusNode{}, errors.New("状态名称不能为空")
	}
	color := strings.TrimSpace(in.StatusColor)
	if color == "" {
		color = "blue"
	}

	data, err := s.store.LoadData()
	if err != nil {
		return model.StatusNode{}, err
	}

	if in.StatusID != "" {
		// Prevent editing the only active or only terminal status into violating floor invariant
		activeCount, termCount := 0, 0
		var prev model.StatusNode
		idx := -1
		for i, st := range data.Statuses {
			if st.TerminalFlag {
				termCount++
			} else {
				activeCount++
			}
			if st.StatusID == in.StatusID {
				prev = st
				idx = i
			}
		}
		if idx < 0 {
			return model.StatusNode{}, errors.New("未找到要修改的状态")
		}
		if prev.TerminalFlag && !in.TerminalFlag && termCount <= 1 {
			return model.StatusNode{}, errors.New("至少需要保留 1 个终态（如已完成）")
		}
		if !prev.TerminalFlag && in.TerminalFlag && activeCount <= 1 {
			return model.StatusNode{}, errors.New("至少需要保留 1 个活跃状态")
		}
		data.Statuses[idx].StatusLabel = label
		data.Statuses[idx].StatusColor = color
		data.Statuses[idx].TerminalFlag = in.TerminalFlag
		if err := s.store.SaveData(data); err != nil {
			return model.StatusNode{}, err
		}
		return data.Statuses[idx], nil
	}

	st := model.StatusNode{
		StatusID:     newID("st"),
		StatusLabel:  label,
		StatusColor:  color,
		TerminalFlag: in.TerminalFlag,
		SortOrder:    len(data.Statuses) + 1,
	}
	data.Statuses = append(data.Statuses, st)
	if err := s.store.SaveData(data); err != nil {
		return model.StatusNode{}, err
	}
	return st, nil
}

func (s *Service) DeleteStatus(statusID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	activeCount, termCount := 0, 0
	var target model.StatusNode
	found := false
	for _, st := range data.Statuses {
		if st.TerminalFlag {
			termCount++
		} else {
			activeCount++
		}
		if st.StatusID == statusID {
			target = st
			found = true
		}
	}
	if !found {
		return errors.New("状态不存在")
	}
	if target.TerminalFlag && termCount <= 1 {
		return errors.New("至少需要保留 1 个终态（如已完成）")
	}
	if !target.TerminalFlag && activeCount <= 1 {
		return errors.New("至少需要保留 1 个活跃状态")
	}

	remaining := make([]model.StatusNode, 0, len(data.Statuses)-1)
	for _, st := range data.Statuses {
		if st.StatusID == statusID {
			continue
		}
		remaining = append(remaining, st)
	}
	for i := range remaining {
		remaining[i].SortOrder = i + 1
	}

	fallbackSt, _ := findFirstActiveStatus(remaining)
	for i := range data.Memos {
		if data.Memos[i].TodoFlag && data.Memos[i].StatusID == statusID {
			data.Memos[i].StatusID = fallbackSt.StatusID
			if !fallbackSt.TerminalFlag {
				data.Memos[i].CompletedTime = ""
			}
		}
	}
	data.Statuses = remaining
	return s.store.SaveData(data)
}

func (s *Service) ReorderStatuses(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.store.LoadData()
	if err != nil {
		return err
	}
	byID := make(map[string]model.StatusNode, len(data.Statuses))
	for _, st := range data.Statuses {
		byID[st.StatusID] = st
	}
	ordered := make([]model.StatusNode, 0, len(data.Statuses))
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if st, ok := byID[id]; ok {
			ordered = append(ordered, st)
			seen[id] = struct{}{}
		}
	}
	for _, st := range data.Statuses {
		if _, ok := seen[st.StatusID]; !ok {
			ordered = append(ordered, st)
		}
	}
	for i := range ordered {
		ordered[i].SortOrder = i + 1
	}
	data.Statuses = ordered
	return s.store.SaveData(data)
}

func (s *Service) ExportJSON() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.store.LoadData()
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(data, "", "  ")
}

func (s *Service) ImportJSON(raw []byte) (model.AppData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var incoming model.AppData
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return model.AppData{}, fmt.Errorf("备份文件格式不正确: %w", err)
	}
	if incoming.SchemaVersion <= 0 || len(incoming.Categories) == 0 || len(incoming.Statuses) == 0 {
		return model.AppData{}, errors.New("备份文件缺少必要的分类、状态或版本信息")
	}
	activeCount, termCount := 0, 0
	for _, st := range incoming.Statuses {
		if st.TerminalFlag {
			termCount++
		} else {
			activeCount++
		}
	}
	if activeCount == 0 || termCount == 0 {
		return model.AppData{}, errors.New("备份文件的状态列表至少需包含 1 个活跃状态与 1 个终态")
	}
	if incoming.Memos == nil {
		incoming.Memos = []model.Memo{}
	}
	for i := range incoming.Memos {
		if incoming.Memos[i].Tags == nil {
			incoming.Memos[i].Tags = []string{}
		}
		if incoming.Memos[i].Subtasks == nil {
			incoming.Memos[i].Subtasks = []model.Subtask{}
		}
		if incoming.Memos[i].Transitions == nil {
			incoming.Memos[i].Transitions = []model.TransitionLog{}
		}
	}
	if err := s.store.SaveData(incoming); err != nil {
		return model.AppData{}, err
	}
	return incoming, nil
}

func (s *Service) GetSettings() (model.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.store.LoadSettings()
}

func (s *Service) SaveSettings(cfg model.AppSettings) (model.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.SaveSettings(cfg); err != nil {
		return model.AppSettings{}, err
	}
	return cfg, nil
}
