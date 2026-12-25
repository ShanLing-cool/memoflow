package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"memoflow/internal/model"
)

const (
	dataFileName     = "data.json"
	dataBakFileName  = "data.json.bak"
	settingsFileName = "settings.json"
)

type Store struct {
	mu      sync.Mutex
	dataDir string
}

func ResolveDataDir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	if envDir := os.Getenv("MEMOFLOW_DATA_DIR"); envDir != "" {
		return envDir, nil
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法定位本地数据目录: %w", err)
	}
	return filepath.Join(cfgDir, "MemoFlow"), nil
}

func NewStore(dataDir string) (*Store, error) {
	resolved, err := ResolveDataDir(dataDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(resolved, 0o755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}
	s := &Store{dataDir: resolved}
	if err := s.ensureInitialized(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) DataDir() string {
	return s.dataDir
}

func (s *Store) dataPath() string {
	return filepath.Join(s.dataDir, dataFileName)
}

func (s *Store) backupPath() string {
	return filepath.Join(s.dataDir, dataBakFileName)
}

func (s *Store) settingsPath() string {
	return filepath.Join(s.dataDir, settingsFileName)
}

func defaultSettings() model.AppSettings {
	return model.AppSettings{
		Hotkey:            "Alt+Space",
		HotkeyEnabledFlag: true,
		CloseToTrayFlag:   true,
		AutostartFlag:     false,
		ThemeMode:         "system",
	}
}

func seedData() model.AppData {
	now := time.Now()
	nowStr := now.Format("2006-01-02 15:04:05")
	todayStr := now.Format("2006-01-02")

	return model.AppData{
		SchemaVersion: model.CurrentSchemaVersion,
		Categories: []model.Category{
			{
				CategoryID:      "cat_work",
				CategoryName:    "工作研发",
				CategoryIcon:    "code",
				CategoryColor:   "blue",
				DefaultTodoFlag: true,
				SortOrder:       1,
				CreateTime:      nowStr,
			},
			{
				CategoryID:      "cat_release",
				CategoryName:    "跟进事项",
				CategoryIcon:    "rocket",
				CategoryColor:   "amber",
				DefaultTodoFlag: true,
				SortOrder:       2,
				CreateTime:      nowStr,
			},
			{
				CategoryID:      "cat_life",
				CategoryName:    "生活杂事",
				CategoryIcon:    "shopping-cart",
				CategoryColor:   "teal",
				DefaultTodoFlag: true,
				SortOrder:       3,
				CreateTime:      nowStr,
			},
			{
				CategoryID:      "cat_idea",
				CategoryName:    "学习灵感",
				CategoryIcon:    "lightbulb",
				CategoryColor:   "purple",
				DefaultTodoFlag: false,
				SortOrder:       4,
				CreateTime:      nowStr,
			},
		},
		Statuses: []model.StatusNode{
			{
				StatusID:     "st_todo",
				StatusLabel:  "待处理",
				StatusColor:  "blue",
				TerminalFlag: false,
				SortOrder:    1,
			},
			{
				StatusID:     "st_doing",
				StatusLabel:  "进行中",
				StatusColor:  "amber",
				TerminalFlag: false,
				SortOrder:    2,
			},
			{
				StatusID:     "st_waiting",
				StatusLabel:  "等待确认",
				StatusColor:  "purple",
				TerminalFlag: false,
				SortOrder:    3,
			},
			{
				StatusID:     "st_done",
				StatusLabel:  "已完成",
				StatusColor:  "teal",
				TerminalFlag: true,
				SortOrder:    4,
			},
		},
		Memos: []model.Memo{
			{
				MemoID:      "memo_welcome_todo",
				MemoContent: "欢迎使用轻记 MemoFlow！点击右侧状态胶囊即可流转状态，也可以去「分类与设置」自定义分类图标和呼出快捷键 #新手引导",
				CategoryID:  "cat_work",
				TodoFlag:    true,
				StatusID:    "st_todo",
				DueDate:     todayStr,
				Tags:        []string{"#新手引导"},
				Subtasks: []model.Subtask{
					{SubtaskID: "sub_welcome_1", SubtaskText: "试着点击上方输入框随手记一条待办（支持 Ctrl+Enter）", DoneFlag: false},
					{SubtaskID: "sub_welcome_2", SubtaskText: "按全局快捷键 Alt+Space 体验随时呼出或隐藏窗口", DoneFlag: false},
				},
				Transitions: []model.TransitionLog{
					{TransitionTime: nowStr, FromLabel: "新建", ToLabel: "待处理"},
				},
				ArchivedFlag:  false,
				Deleted:       0,
				CreateTime:    nowStr,
				UpdateTime:    nowStr,
				CompletedTime: "",
			},
			{
				MemoID:        "memo_welcome_note",
				MemoContent:   "纯备忘卡片不会占用待办看板；如果之后发现需要持续跟进，点击右上角「+ 转为待办」即可纳入状态流转和时间视图。办完的事可以「归档」收纳 #小技巧",
				CategoryID:    "cat_idea",
				TodoFlag:      false,
				StatusID:      "",
				DueDate:       "",
				Tags:          []string{"#小技巧"},
				Subtasks:      []model.Subtask{},
				Transitions:   []model.TransitionLog{},
				ArchivedFlag:  false,
				Deleted:       0,
				CreateTime:    nowStr,
				UpdateTime:    nowStr,
				CompletedTime: "",
			},
		},
	}
}

func (s *Store) ensureInitialized() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Ensure data.json exists and is valid (recovering from .bak if corrupted)
	if _, err := os.Stat(s.dataPath()); errors.Is(err, os.ErrNotExist) {
		if _, bakErr := os.Stat(s.backupPath()); bakErr == nil {
			if bakData, readErr := readAndValidateData(s.backupPath()); readErr == nil {
				if writeErr := atomicWriteJSON(s.dataPath(), "", bakData); writeErr != nil {
					return writeErr
				}
			} else if writeErr := atomicWriteJSON(s.dataPath(), "", seedData()); writeErr != nil {
				return writeErr
			}
		} else if writeErr := atomicWriteJSON(s.dataPath(), "", seedData()); writeErr != nil {
			return writeErr
		}
	} else if err == nil {
		if _, readErr := readAndValidateData(s.dataPath()); readErr != nil {
			if bakData, bakReadErr := readAndValidateData(s.backupPath()); bakReadErr == nil {
				if writeErr := atomicWriteJSON(s.dataPath(), "", bakData); writeErr != nil {
					return writeErr
				}
			} else {
				return fmt.Errorf("数据文件损坏且无可用备份: %w", readErr)
			}
		}
	} else {
		return err
	}

	// Ensure settings.json exists
	if _, err := os.Stat(s.settingsPath()); errors.Is(err, os.ErrNotExist) {
		if writeErr := atomicWriteJSON(s.settingsPath(), "", defaultSettings()); writeErr != nil {
			return writeErr
		}
	}
	return nil
}

func readAndValidateData(path string) (model.AppData, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return model.AppData{}, err
	}
	var data model.AppData
	if err := json.Unmarshal(raw, &data); err != nil {
		return model.AppData{}, err
	}
	if data.SchemaVersion <= 0 {
		return model.AppData{}, errors.New("invalid schema_version")
	}
	if data.Categories == nil {
		data.Categories = []model.Category{}
	}
	if data.Statuses == nil {
		data.Statuses = []model.StatusNode{}
	}
	if data.Memos == nil {
		data.Memos = []model.Memo{}
	}
	for i := range data.Memos {
		if data.Memos[i].Tags == nil {
			data.Memos[i].Tags = []string{}
		}
		if data.Memos[i].Subtasks == nil {
			data.Memos[i].Subtasks = []model.Subtask{}
		}
		if data.Memos[i].Transitions == nil {
			data.Memos[i].Transitions = []model.TransitionLog{}
		}
	}
	return data, nil
}

func (s *Store) LoadData() (model.AppData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := readAndValidateData(s.dataPath())
	if err == nil {
		return data, nil
	}
	// Fallback to backup if main file became corrupt
	bakData, bakErr := readAndValidateData(s.backupPath())
	if bakErr == nil {
		_ = atomicWriteJSON(s.dataPath(), "", bakData)
		return bakData, nil
	}
	return model.AppData{}, fmt.Errorf("读取数据失败: %w", err)
}

func (s *Store) SaveData(data model.AppData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if data.SchemaVersion <= 0 {
		data.SchemaVersion = model.CurrentSchemaVersion
	}
	return atomicWriteJSON(s.dataPath(), s.backupPath(), data)
}

func (s *Store) BackupDataFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.dataPath())
	if err != nil {
		return err
	}
	return os.WriteFile(s.backupPath(), raw, 0o600)
}

func (s *Store) LoadSettings() (model.AppSettings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := os.ReadFile(s.settingsPath())
	if err != nil {
		return defaultSettings(), nil
	}
	cfg := defaultSettings()
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return defaultSettings(), nil
	}
	if cfg.ThemeMode == "" {
		cfg.ThemeMode = "system"
	}
	return cfg, nil
}

func (s *Store) SaveSettings(cfg model.AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return atomicWriteJSON(s.settingsPath(), "", cfg)
}

func atomicWriteJSON(targetPath, backupPath string, payload any) error {
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := targetPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	if backupPath != "" {
		if existing, readErr := os.ReadFile(targetPath); readErr == nil && len(existing) > 0 {
			_ = os.WriteFile(backupPath, existing, 0o600)
		}
	}

	// On Windows, os.Rename fails if target exists in some cases; remove-free replacement via rename fallback
	if err := os.Rename(tmpPath, targetPath); err != nil {
		if removeErr := os.Remove(targetPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			_ = os.Remove(tmpPath)
			return err
		}
		if retryErr := os.Rename(tmpPath, targetPath); retryErr != nil {
			_ = os.Remove(tmpPath)
			return retryErr
		}
	}
	return nil
}
