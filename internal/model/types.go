package model

const CurrentSchemaVersion = 1

type Category struct {
	CategoryID      string `json:"category_id"`
	CategoryName    string `json:"category_name"`
	CategoryIcon    string `json:"category_icon"`
	CategoryColor   string `json:"category_color"`
	DefaultTodoFlag bool   `json:"default_todo_flag"`
	SortOrder       int    `json:"sort_order"`
	CreateTime      string `json:"create_time"`
}

type StatusNode struct {
	StatusID     string `json:"status_id"`
	StatusLabel  string `json:"status_label"`
	StatusColor  string `json:"status_color"`
	TerminalFlag bool   `json:"terminal_flag"`
	SortOrder    int    `json:"sort_order"`
}

type Subtask struct {
	SubtaskID   string `json:"subtask_id"`
	SubtaskText string `json:"subtask_text"`
	DoneFlag    bool   `json:"done_flag"`
}

type TransitionLog struct {
	TransitionTime string `json:"transition_time"`
	FromLabel      string `json:"from_label"`
	ToLabel        string `json:"to_label"`
}

type Memo struct {
	MemoID        string          `json:"memo_id"`
	MemoContent   string          `json:"memo_content"`
	CategoryID    string          `json:"category_id"`
	TodoFlag      bool            `json:"todo_flag"`
	StatusID      string          `json:"status_id"`
	DueDate       string          `json:"due_date"`
	Tags          []string        `json:"tags"`
	Subtasks      []Subtask       `json:"subtasks"`
	Transitions   []TransitionLog `json:"transitions"`
	ArchivedFlag  bool            `json:"archived_flag"`
	Deleted       int             `json:"deleted"`
	CreateTime    string          `json:"create_time"`
	UpdateTime    string          `json:"update_time"`
	CompletedTime string          `json:"completed_time"`
}

type AppData struct {
	SchemaVersion int          `json:"schema_version"`
	Categories    []Category   `json:"categories"`
	Statuses      []StatusNode `json:"statuses"`
	Memos         []Memo       `json:"memos"`
}

type AppSettings struct {
	Hotkey            string `json:"hotkey"`
	HotkeyEnabledFlag bool   `json:"hotkey_enabled_flag"`
	CloseToTrayFlag   bool   `json:"close_to_tray_flag"`
	AutostartFlag     bool   `json:"autostart_flag"`
	ThemeMode         string `json:"theme_mode"`
}

type BootstrapResponse struct {
	Data          AppData     `json:"data"`
	Settings      AppSettings `json:"settings"`
	HotkeyWarning string      `json:"hotkey_warning"`
}

type CreateMemoInput struct {
	MemoContent string   `json:"memo_content"`
	CategoryID  string   `json:"category_id"`
	TodoFlag    bool     `json:"todo_flag"`
	DueDate     string   `json:"due_date"`
	Subtasks    []string `json:"subtasks"`
}

type UpdateMemoInput struct {
	MemoID      string    `json:"memo_id"`
	MemoContent string    `json:"memo_content"`
	CategoryID  string    `json:"category_id"`
	TodoFlag    bool      `json:"todo_flag"`
	StatusID    string    `json:"status_id"`
	DueDate     string    `json:"due_date"`
	Subtasks    []Subtask `json:"subtasks"`
}

type CategoryInput struct {
	CategoryID      string `json:"category_id"`
	CategoryName    string `json:"category_name"`
	CategoryIcon    string `json:"category_icon"`
	CategoryColor   string `json:"category_color"`
	DefaultTodoFlag bool   `json:"default_todo_flag"`
}

type StatusInput struct {
	StatusID     string `json:"status_id"`
	StatusLabel  string `json:"status_label"`
	StatusColor  string `json:"status_color"`
	TerminalFlag bool   `json:"terminal_flag"`
}
