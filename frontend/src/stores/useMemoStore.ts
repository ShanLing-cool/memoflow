import { reactive, ref } from 'vue'
import { backendApi, onRuntimeEvent } from '@/api/bridge'
import { todayDateString } from '@/utils/memoHelpers'
import type {
  AppData,
  AppSettings,
  Category,
  CategoryInput,
  CreateMemoInput,
  MainView,
  Memo,
  StatusInput,
  StatusNode,
  ThemeMode,
  UpdateMemoInput
} from '@/types/memo'

interface ToastState {
  visible: boolean
  message: string
  tone: 'info' | 'error'
  undoLabel: string
  undoFn: (() => Promise<void> | void) | null
}

const data = reactive<AppData>({
  schema_version: 1,
  categories: [],
  statuses: [],
  memos: []
})

const settings = reactive<AppSettings>({
  hotkey: 'Alt+Space',
  hotkey_enabled_flag: true,
  close_to_tray_flag: true,
  autostart_flag: false,
  theme_mode: 'system'
})

const activeView = ref<MainView>('stream')
const loading = ref(false)
const hotkeyWarning = ref('')
const editingMemo = ref<Memo | null>(null)
const historyMemo = ref<Memo | null>(null)
const pendingComposerFocus = ref(false)
const todayStr = ref(todayDateString())

const toast = reactive<ToastState>({
  visible: false,
  message: '',
  tone: 'info',
  undoLabel: '',
  undoFn: null
})

let toastTimer: ReturnType<typeof setTimeout> | null = null
let runtimeBound = false

function applyTheme(mode: string) {
  const root = document.documentElement
  const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches
  const isDark = mode === 'dark' || (mode === 'system' && prefersDark)
  root.classList.toggle('dark', isDark)
}

function showToast(
  message: string,
  options?: { tone?: 'info' | 'error'; undoFn?: () => Promise<void> | void; undoLabel?: string }
) {
  toast.message = message
  toast.tone = options?.tone ?? 'info'
  toast.undoFn = options?.undoFn ?? null
  toast.undoLabel = options?.undoLabel ?? (options?.undoFn ? '撤销' : '')
  toast.visible = true
  if (toastTimer) clearTimeout(toastTimer)
  toastTimer = setTimeout(
    () => {
      toast.visible = false
      toast.undoFn = null
    },
    options?.undoFn ? 5000 : 2400
  )
}

function formatErr(err: unknown): string {
  if (typeof err === 'string') return err
  if (err && typeof err === 'object' && 'message' in err) {
    return String((err as { message: unknown }).message)
  }
  return '操作失败，请重试'
}

function replaceData(next: AppData) {
  data.schema_version = next.schema_version
  data.categories = next.categories || []
  data.statuses = next.statuses || []
  data.memos = next.memos || []
}

function replaceSettings(next: AppSettings) {
  settings.hotkey = next.hotkey
  settings.hotkey_enabled_flag = next.hotkey_enabled_flag
  settings.close_to_tray_flag = next.close_to_tray_flag
  settings.autostart_flag = next.autostart_flag
  settings.theme_mode = next.theme_mode
  applyTheme(next.theme_mode)
}

function upsertMemo(memo: Memo) {
  const idx = data.memos.findIndex((m) => m.memo_id === memo.memo_id)
  if (idx >= 0) {
    data.memos.splice(idx, 1, memo)
  } else {
    data.memos.unshift(memo)
  }
  if (historyMemo.value?.memo_id === memo.memo_id) {
    historyMemo.value = memo
  }
}

async function refreshAll() {
  const res = await backendApi.GetBootstrap()
  replaceData(res.data)
  replaceSettings(res.settings)
  hotkeyWarning.value = res.hotkey_warning || ''
}

function refreshToday() {
  const cur = todayDateString()
  if (todayStr.value !== cur) {
    todayStr.value = cur
  }
}

function consumeComposerFocus(): boolean {
  if (!pendingComposerFocus.value) return false
  pendingComposerFocus.value = false
  return true
}

async function init() {
  loading.value = true
  try {
    refreshToday()
    await refreshAll()
    if (!runtimeBound) {
      runtimeBound = true
      onRuntimeEvent('quick-capture', () => {
        activeView.value = 'stream'
        pendingComposerFocus.value = true
      })
      onRuntimeEvent('autostart-changed', (enabled: unknown) => {
        settings.autostart_flag = Boolean(enabled)
      })
      onRuntimeEvent('hotkey-warning', (msg: unknown) => {
        hotkeyWarning.value = String(msg || '')
      })
      window.setInterval(refreshToday, 60_000)
      window.addEventListener('focus', refreshToday)
      document.addEventListener('visibilitychange', () => {
        if (document.visibilityState === 'visible') refreshToday()
      })
      if (window.matchMedia) {
        window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
          if (settings.theme_mode === 'system') applyTheme('system')
        })
      }
    }
  } catch (err) {
    showToast(formatErr(err), { tone: 'error' })
  } finally {
    loading.value = false
  }
}

export function useMemoStore() {
  const getCategory = (id: string): Category | undefined =>
    data.categories.find((c) => c.category_id === id) ?? data.categories[0]

  const getStatus = (id: string): StatusNode | undefined =>
    data.statuses.find((s) => s.status_id === id) ?? data.statuses[0]

  const getNextStatus = (curId: string): StatusNode | undefined => {
    if (!data.statuses.length) return undefined
    const idx = data.statuses.findIndex((s) => s.status_id === curId)
    return data.statuses[(idx + 1) % data.statuses.length]
  }

  async function createMemo(input: CreateMemoInput) {
    try {
      const memo = await backendApi.CreateMemo(input)
      upsertMemo(memo)
      showToast(memo.todo_flag ? '已记录为待办事项' : '已记录为备忘')
      return memo
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
      throw err
    }
  }

  async function updateMemo(input: UpdateMemoInput) {
    try {
      const memo = await backendApi.UpdateMemo(input)
      upsertMemo(memo)
      editingMemo.value = null
      showToast('已保存修改')
      return memo
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
      throw err
    }
  }

  async function transitionStatus(memoId: string, targetStatusId?: string) {
    const cur = data.memos.find((m) => m.memo_id === memoId)
    if (!cur) return
    const next = targetStatusId
      ? data.statuses.find((s) => s.status_id === targetStatusId)
      : getNextStatus(cur.status_id)
    if (!next || next.status_id === cur.status_id) return
    const prevLabel = getStatus(cur.status_id)?.status_label ?? ''
    try {
      const updated = await backendApi.TransitionMemoStatus(memoId, next.status_id)
      upsertMemo(updated)
      showToast(`状态已流转：${prevLabel} → ${next.status_label}`)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function toggleSubtask(memoId: string, subtaskId: string) {
    try {
      const updated = await backendApi.ToggleSubtask(memoId, subtaskId)
      upsertMemo(updated)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function convertToTodo(memoId: string, dueDate = '') {
    try {
      const updated = await backendApi.ConvertToTodo(memoId, dueDate)
      upsertMemo(updated)
      showToast('已转为待办事项')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function toggleArchive(memoId: string) {
    const cur = data.memos.find((m) => m.memo_id === memoId)
    if (!cur) return
    const nextArchived = !cur.archived_flag
    try {
      const updated = await backendApi.SetArchived(memoId, nextArchived)
      upsertMemo(updated)
      showToast(nextArchived ? '已移入归档' : '已从归档恢复', {
        undoFn: async () => {
          const reverted = await backendApi.SetArchived(memoId, !nextArchived)
          upsertMemo(reverted)
          showToast('已撤销归档操作')
        }
      })
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function softDeleteMemo(memoId: string) {
    try {
      await backendApi.SoftDeleteMemo(memoId)
      const target = data.memos.find((m) => m.memo_id === memoId)
      if (target) target.deleted = 1
      showToast('已移入回收站', {
        undoFn: async () => {
          const restored = await backendApi.RestoreMemo(memoId)
          upsertMemo(restored)
          showToast('已从回收站恢复')
        }
      })
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function restoreMemo(memoId: string) {
    try {
      const restored = await backendApi.RestoreMemo(memoId)
      upsertMemo(restored)
      showToast('已恢复到列表')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function hardDeleteMemo(memoId: string) {
    try {
      await backendApi.HardDeleteMemo(memoId)
      data.memos = data.memos.filter((m) => m.memo_id !== memoId)
      showToast('已彻底删除')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function emptyTrash() {
    try {
      const count = await backendApi.EmptyTrash()
      data.memos = data.memos.filter((m) => m.deleted === 0)
      showToast(`已清空回收站（共 ${count} 条）`)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function saveCategory(input: CategoryInput) {
    try {
      await backendApi.SaveCategory(input)
      await refreshAll()
      showToast(input.category_id ? '分类已更新' : `已添加分类「${input.category_name}」`)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
      throw err
    }
  }

  async function deleteCategory(categoryId: string) {
    try {
      await backendApi.DeleteCategory(categoryId)
      await refreshAll()
      showToast('已删除分类，其下记录已归入默认分类')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function reorderCategories(ids: string[]) {
    try {
      await backendApi.ReorderCategories(ids)
      await refreshAll()
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function saveStatus(input: StatusInput) {
    try {
      await backendApi.SaveStatus(input)
      await refreshAll()
      showToast(input.status_id ? '状态已更新' : `已新增状态「${input.status_label}」`)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
      throw err
    }
  }

  async function deleteStatus(statusId: string) {
    try {
      await backendApi.DeleteStatus(statusId)
      await refreshAll()
      showToast('已删除状态，其下待办已迁移至首个活跃状态')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function reorderStatuses(ids: string[]) {
    try {
      await backendApi.ReorderStatuses(ids)
      await refreshAll()
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function updateHotkey(spec: string, enabled: boolean) {
    try {
      const updated = await backendApi.UpdateHotkey(spec, enabled)
      replaceSettings(updated)
      hotkeyWarning.value = ''
      showToast(enabled ? `全局快捷键已生效：${updated.hotkey}` : '已关闭全局快捷键')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
      throw err
    }
  }

  async function updateCloseBehavior(closeToTray: boolean) {
    try {
      const updated = await backendApi.UpdateCloseBehavior(closeToTray)
      replaceSettings(updated)
      showToast(closeToTray ? '关闭窗口将最小化到系统托盘' : '关闭窗口将直接退出程序')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function updateAutostart(enabled: boolean) {
    try {
      const updated = await backendApi.UpdateAutostart(enabled)
      replaceSettings(updated)
      showToast(enabled ? '已开启开机自动启动（静默进托盘）' : '已关闭开机自动启动')
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function updateTheme(mode: ThemeMode) {
    try {
      const updated = await backendApi.UpdateTheme(mode)
      replaceSettings(updated)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function exportBackup() {
    try {
      const savedPath = await backendApi.ExportBackupDialog()
      if (savedPath) showToast(`备份已导出：${savedPath}`)
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function importBackup() {
    try {
      const imported = await backendApi.ImportBackupDialog()
      if (imported && imported.schema_version) {
        replaceData(imported)
        showToast('备份已成功恢复')
      }
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function openDataDir() {
    try {
      await backendApi.OpenDataDir()
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  async function runUndo() {
    if (!toast.undoFn) return
    const fn = toast.undoFn
    toast.visible = false
    toast.undoFn = null
    try {
      await fn()
    } catch (err) {
      showToast(formatErr(err), { tone: 'error' })
    }
  }

  return {
    data,
    settings,
    activeView,
    loading,
    hotkeyWarning,
    editingMemo,
    historyMemo,
    pendingComposerFocus,
    consumeComposerFocus,
    todayStr,
    refreshToday,
    toast,
    init,
    refreshAll,
    showToast,
    runUndo,
    getCategory,
    getStatus,
    getNextStatus,
    createMemo,
    updateMemo,
    transitionStatus,
    toggleSubtask,
    convertToTodo,
    toggleArchive,
    softDeleteMemo,
    restoreMemo,
    hardDeleteMemo,
    emptyTrash,
    saveCategory,
    deleteCategory,
    reorderCategories,
    saveStatus,
    deleteStatus,
    reorderStatuses,
    updateHotkey,
    updateCloseBehavior,
    updateAutostart,
    updateTheme,
    exportBackup,
    importBackup,
    openDataDir
  }
}
