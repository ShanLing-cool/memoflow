export type ColorToken = 'blue' | 'teal' | 'amber' | 'purple' | 'rose' | 'slate'
export type ThemeMode = 'system' | 'light' | 'dark'
export type MainView = 'stream' | 'board' | 'timeline' | 'settings'

export interface Category {
  category_id: string
  category_name: string
  category_icon: string
  category_color: ColorToken | string
  default_todo_flag: boolean
  sort_order: number
  create_time: string
}

export interface StatusNode {
  status_id: string
  status_label: string
  status_color: ColorToken | string
  terminal_flag: boolean
  sort_order: number
}

export interface Subtask {
  subtask_id: string
  subtask_text: string
  done_flag: boolean
}

export interface TransitionLog {
  transition_time: string
  from_label: string
  to_label: string
}

export interface Memo {
  memo_id: string
  memo_content: string
  category_id: string
  todo_flag: boolean
  status_id: string
  due_date: string
  tags: string[]
  subtasks: Subtask[]
  transitions: TransitionLog[]
  archived_flag: boolean
  deleted: number
  create_time: string
  update_time: string
  completed_time: string
}

export interface AppData {
  schema_version: number
  categories: Category[]
  statuses: StatusNode[]
  memos: Memo[]
}

export interface AppSettings {
  hotkey: string
  hotkey_enabled_flag: boolean
  close_to_tray_flag: boolean
  autostart_flag: boolean
  theme_mode: ThemeMode | string
}

export interface BootstrapResponse {
  data: AppData
  settings: AppSettings
  hotkey_warning: string
}

export interface CreateMemoInput {
  memo_content: string
  category_id: string
  todo_flag: boolean
  due_date: string
  subtasks: string[]
}

export interface UpdateMemoInput {
  memo_id: string
  memo_content: string
  category_id: string
  todo_flag: boolean
  status_id: string
  due_date: string
  subtasks: Subtask[]
}

export interface CategoryInput {
  category_id: string
  category_name: string
  category_icon: string
  category_color: string
  default_todo_flag: boolean
}

export interface StatusInput {
  status_id: string
  status_label: string
  status_color: string
  terminal_flag: boolean
}

export const COLOR_PALETTE: { id: ColorToken; label: string; varName: string }[] = [
  { id: 'blue', label: '海蓝', varName: '--chart-1' },
  { id: 'teal', label: '青绿', varName: '--chart-2' },
  { id: 'amber', label: '琥珀', varName: '--chart-3' },
  { id: 'purple', label: '紫罗兰', varName: '--chart-4' },
  { id: 'rose', label: '玫红', varName: '--chart-5' },
  { id: 'slate', label: '岩灰', varName: '--chart-6' }
]
