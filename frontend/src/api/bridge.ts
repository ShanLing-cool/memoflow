import type {
  AppData,
  AppSettings,
  BootstrapResponse,
  Category,
  CategoryInput,
  CreateMemoInput,
  Memo,
  StatusInput,
  StatusNode,
  UpdateMemoInput
} from '@/types/memo'

interface WailsAppAPI {
  GetBootstrap(): Promise<BootstrapResponse>
  CreateMemo(input: CreateMemoInput): Promise<Memo>
  UpdateMemo(input: UpdateMemoInput): Promise<Memo>
  TransitionMemoStatus(memoID: string, targetStatusID: string): Promise<Memo>
  ToggleSubtask(memoID: string, subtaskID: string): Promise<Memo>
  ConvertToTodo(memoID: string, dueDate: string): Promise<Memo>
  SetArchived(memoID: string, archived: boolean): Promise<Memo>
  SoftDeleteMemo(memoID: string): Promise<void>
  RestoreMemo(memoID: string): Promise<Memo>
  HardDeleteMemo(memoID: string): Promise<void>
  EmptyTrash(): Promise<number>
  SaveCategory(input: CategoryInput): Promise<Category>
  DeleteCategory(categoryID: string): Promise<void>
  ReorderCategories(ids: string[]): Promise<void>
  SaveStatus(input: StatusInput): Promise<StatusNode>
  DeleteStatus(statusID: string): Promise<void>
  ReorderStatuses(ids: string[]): Promise<void>
  UpdateHotkey(spec: string, enabled: boolean): Promise<AppSettings>
  UpdateCloseBehavior(closeToTray: boolean): Promise<AppSettings>
  UpdateAutostart(enabled: boolean): Promise<AppSettings>
  UpdateTheme(mode: string): Promise<AppSettings>
  ExportBackupDialog(): Promise<string>
  ImportBackupDialog(): Promise<AppData>
  OpenDataDir(): Promise<void>
}

interface WailsRuntime {
  EventsOn(eventName: string, callback: (...args: unknown[]) => void): () => void
  BrowserOpenURL(url: string): void
}

declare global {
  interface Window {
    go?: { main?: { App?: WailsAppAPI } }
    runtime?: WailsRuntime
  }
}

function getApp(): WailsAppAPI {
  const api = window.go?.main?.App
  if (!api) {
    throw new Error('桌面运行时未就绪，请在轻记 MemoFlow 应用内运行')
  }
  return api
}

export const backendApi: WailsAppAPI = {
  GetBootstrap: () => getApp().GetBootstrap(),
  CreateMemo: (input) => getApp().CreateMemo(input),
  UpdateMemo: (input) => getApp().UpdateMemo(input),
  TransitionMemoStatus: (memoID, targetStatusID) => getApp().TransitionMemoStatus(memoID, targetStatusID),
  ToggleSubtask: (memoID, subtaskID) => getApp().ToggleSubtask(memoID, subtaskID),
  ConvertToTodo: (memoID, dueDate) => getApp().ConvertToTodo(memoID, dueDate),
  SetArchived: (memoID, archived) => getApp().SetArchived(memoID, archived),
  SoftDeleteMemo: (memoID) => getApp().SoftDeleteMemo(memoID),
  RestoreMemo: (memoID) => getApp().RestoreMemo(memoID),
  HardDeleteMemo: (memoID) => getApp().HardDeleteMemo(memoID),
  EmptyTrash: () => getApp().EmptyTrash(),
  SaveCategory: (input) => getApp().SaveCategory(input),
  DeleteCategory: (categoryID) => getApp().DeleteCategory(categoryID),
  ReorderCategories: (ids) => getApp().ReorderCategories(ids),
  SaveStatus: (input) => getApp().SaveStatus(input),
  DeleteStatus: (statusID) => getApp().DeleteStatus(statusID),
  ReorderStatuses: (ids) => getApp().ReorderStatuses(ids),
  UpdateHotkey: (spec, enabled) => getApp().UpdateHotkey(spec, enabled),
  UpdateCloseBehavior: (closeToTray) => getApp().UpdateCloseBehavior(closeToTray),
  UpdateAutostart: (enabled) => getApp().UpdateAutostart(enabled),
  UpdateTheme: (mode) => getApp().UpdateTheme(mode),
  ExportBackupDialog: () => getApp().ExportBackupDialog(),
  ImportBackupDialog: () => getApp().ImportBackupDialog(),
  OpenDataDir: () => getApp().OpenDataDir()
}

export function onRuntimeEvent(eventName: string, cb: (...args: unknown[]) => void): () => void {
  if (window.runtime?.EventsOn) {
    return window.runtime.EventsOn(eventName, cb)
  }
  return () => {}
}

export function openExternalURL(url: string): void {
  if (window.runtime?.BrowserOpenURL) {
    window.runtime.BrowserOpenURL(url)
  } else {
    window.open(url, '_blank', 'noopener,noreferrer')
  }
}
