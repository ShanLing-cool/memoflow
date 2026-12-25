package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"memoflow/internal/model"
	"memoflow/internal/service"
	"memoflow/internal/store"
	"memoflow/internal/winapi"
)

const appWindowTitle = "轻记 MemoFlow"

type App struct {
	ctx           context.Context
	store         *store.Store
	svc           *service.Service
	hotkeyMgr     *winapi.HotkeyManager
	tray          *winapi.Tray
	iconBytes     []byte
	startHidden   bool
	windowMu      sync.Mutex
	quitting      atomic.Bool
	windowHidden  atomic.Bool
	hotkeyWarning string
}

func NewApp(iconBytes []byte, startHidden bool) (*App, error) {
	st, err := store.NewStore("")
	if err != nil {
		return nil, err
	}
	svc, err := service.NewService(st)
	if err != nil {
		return nil, err
	}
	a := &App{
		store:       st,
		svc:         svc,
		iconBytes:   iconBytes,
		startHidden: startHidden,
	}
	a.windowHidden.Store(startHidden)
	return a, nil
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	settings, err := a.svc.GetSettings()
	if err != nil {
		settings = model.AppSettings{
			Hotkey:            "Alt+Space",
			HotkeyEnabledFlag: true,
			CloseToTrayFlag:   true,
			ThemeMode:         "system",
		}
	}

	// Sync autostart flag with real HKCU registry status
	if enabled, _, regErr := winapi.GetAutostartStatus(winapi.DefaultRunSubkey, winapi.DefaultRunValueName); regErr == nil {
		if settings.AutostartFlag != enabled {
			settings.AutostartFlag = enabled
			_, _ = a.svc.SaveSettings(settings)
		}
	}

	// Start global hotkey manager
	a.hotkeyMgr = winapi.NewHotkeyManager(func() {
		a.ToggleWindowFromHotkey()
	})
	if settings.HotkeyEnabledFlag {
		a.registerInitialHotkey(&settings)
	}

	// Start system tray
	tray, trayErr := winapi.NewTray(appWindowTitle, a.iconBytes, settings.AutostartFlag, winapi.TrayCallbacks{
		OnToggleWindow: func() {
			a.ToggleWindowFromTray()
		},
		OnQuickCapture: func() {
			a.ShowAndFocusWindow()
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "quick-capture")
			}
		},
		OnToggleAutostart: func(nextEnabled bool) {
			if _, err := a.UpdateAutostart(nextEnabled); err == nil && a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "autostart-changed", nextEnabled)
			}
		},
		OnQuit: func() {
			a.QuitApp()
		},
	})
	if trayErr == nil {
		a.tray = tray
	}
}

func (a *App) registerInitialHotkey(settings *model.AppSettings) {
	preferred := settings.Hotkey
	if preferred == "" {
		preferred = "Alt+Space"
	}
	if err := a.hotkeyMgr.Register(preferred); err == nil {
		return
	}
	// Fallback from Alt+Space to Ctrl+Shift+M if occupied
	if preferred == "Alt+Space" {
		if err := a.hotkeyMgr.Register("Ctrl+Shift+M"); err == nil {
			settings.Hotkey = "Ctrl+Shift+M"
			_, _ = a.svc.SaveSettings(*settings)
			a.hotkeyWarning = "默认快捷键 Alt+Space 已被其他软件占用，已自动切换为 Ctrl+Shift+M（可在设置中修改）"
			return
		}
		a.hotkeyWarning = "默认快捷键 Alt+Space 和备选 Ctrl+Shift+M 均被占用，请前往「分类与设置」自定义一个快捷键"
		return
	}
	a.hotkeyWarning = fmt.Sprintf("快捷键 %s 当前被其他程序占用，请前往「分类与设置」更换组合键", preferred)
}

func shouldShowOnTrayToggle(windowHidden, minimized bool) bool {
	return windowHidden || minimized
}

func shouldShowOnHotkeyToggle(windowHidden, minimized, foreground bool) bool {
	return windowHidden || minimized || !foreground
}

func shouldHideOnClose(quitting, closeToTray, hasTray bool) bool {
	return !quitting && closeToTray && hasTray
}

func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	settings, err := a.svc.GetSettings()
	closeToTray := err == nil && settings.CloseToTrayFlag
	if shouldHideOnClose(a.quitting.Load(), closeToTray, a.tray != nil) {
		a.HideToTray()
		return true
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	if a.hotkeyMgr != nil {
		a.hotkeyMgr.Close()
	}
	if a.tray != nil {
		a.tray.Close()
	}
}

func (a *App) showAndFocusLocked() {
	if a.ctx == nil {
		return
	}
	a.windowHidden.Store(false)
	wailsRuntime.WindowUnminimise(a.ctx)
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
	winapi.FocusWindowByTitle(appWindowTitle)
	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, false)
}

func (a *App) hideToTrayLocked() {
	if a.ctx == nil {
		return
	}
	a.windowHidden.Store(true)
	wailsRuntime.WindowHide(a.ctx)
}

func (a *App) ShowAndFocusWindow() {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	a.showAndFocusLocked()
}

func (a *App) HideToTray() {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	a.hideToTrayLocked()
}

func (a *App) ToggleWindowFromTray() {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	if a.ctx == nil {
		return
	}
	if shouldShowOnTrayToggle(a.windowHidden.Load(), wailsRuntime.WindowIsMinimised(a.ctx)) {
		a.showAndFocusLocked()
		return
	}
	a.hideToTrayLocked()
}

func (a *App) ToggleWindowFromHotkey() {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	if a.ctx == nil {
		return
	}
	if shouldShowOnHotkeyToggle(
		a.windowHidden.Load(),
		wailsRuntime.WindowIsMinimised(a.ctx),
		winapi.IsWindowTitleForeground(appWindowTitle),
	) {
		a.showAndFocusLocked()
		return
	}
	a.hideToTrayLocked()
}

func (a *App) QuitApp() {
	a.quitting.Store(true)
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

// ---------- Frontend-Bound API Methods ----------

func (a *App) GetBootstrap() (model.BootstrapResponse, error) {
	data, settings, err := a.svc.GetBootstrap()
	if err != nil {
		return model.BootstrapResponse{}, err
	}
	return model.BootstrapResponse{
		Data:          data,
		Settings:      settings,
		HotkeyWarning: a.hotkeyWarning,
	}, nil
}

func (a *App) CreateMemo(in model.CreateMemoInput) (model.Memo, error) {
	return a.svc.CreateMemo(in)
}

func (a *App) UpdateMemo(in model.UpdateMemoInput) (model.Memo, error) {
	return a.svc.UpdateMemo(in)
}

func (a *App) TransitionMemoStatus(memoID, targetStatusID string) (model.Memo, error) {
	return a.svc.TransitionMemoStatus(memoID, targetStatusID)
}

func (a *App) ToggleSubtask(memoID, subtaskID string) (model.Memo, error) {
	return a.svc.ToggleSubtask(memoID, subtaskID)
}

func (a *App) ConvertToTodo(memoID, dueDate string) (model.Memo, error) {
	return a.svc.ConvertToTodo(memoID, dueDate)
}

func (a *App) SetArchived(memoID string, archived bool) (model.Memo, error) {
	return a.svc.SetArchived(memoID, archived)
}

func (a *App) SoftDeleteMemo(memoID string) error {
	return a.svc.SoftDeleteMemo(memoID)
}

func (a *App) RestoreMemo(memoID string) (model.Memo, error) {
	return a.svc.RestoreMemo(memoID)
}

func (a *App) HardDeleteMemo(memoID string) error {
	return a.svc.HardDeleteMemo(memoID)
}

func (a *App) EmptyTrash() (int, error) {
	return a.svc.EmptyTrash()
}

func (a *App) SaveCategory(in model.CategoryInput) (model.Category, error) {
	return a.svc.SaveCategory(in)
}

func (a *App) DeleteCategory(categoryID string) error {
	return a.svc.DeleteCategory(categoryID)
}

func (a *App) ReorderCategories(ids []string) error {
	return a.svc.ReorderCategories(ids)
}

func (a *App) SaveStatus(in model.StatusInput) (model.StatusNode, error) {
	return a.svc.SaveStatus(in)
}

func (a *App) DeleteStatus(statusID string) error {
	return a.svc.DeleteStatus(statusID)
}

func (a *App) ReorderStatuses(ids []string) error {
	return a.svc.ReorderStatuses(ids)
}

func (a *App) UpdateHotkey(spec string, enabled bool) (model.AppSettings, error) {
	settings, err := a.svc.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	if !enabled {
		if a.hotkeyMgr != nil {
			_ = a.hotkeyMgr.Unregister()
		}
		settings.HotkeyEnabledFlag = false
		a.hotkeyWarning = ""
		return a.svc.SaveSettings(settings)
	}

	_, _, normalized, err := winapi.ParseHotkey(spec)
	if err != nil {
		return model.AppSettings{}, err
	}
	if a.hotkeyMgr != nil {
		if err := a.hotkeyMgr.Register(normalized); err != nil {
			// Try to restore previous working hotkey if user had one enabled
			if settings.HotkeyEnabledFlag && settings.Hotkey != "" && settings.Hotkey != normalized {
				_ = a.hotkeyMgr.Register(settings.Hotkey)
			}
			return model.AppSettings{}, err
		}
	}
	settings.Hotkey = normalized
	settings.HotkeyEnabledFlag = true
	a.hotkeyWarning = ""
	return a.svc.SaveSettings(settings)
}

func (a *App) UpdateCloseBehavior(closeToTray bool) (model.AppSettings, error) {
	settings, err := a.svc.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	settings.CloseToTrayFlag = closeToTray
	return a.svc.SaveSettings(settings)
}

func (a *App) UpdateAutostart(enabled bool) (model.AppSettings, error) {
	exePath, err := os.Executable()
	if err != nil {
		return model.AppSettings{}, fmt.Errorf("获取程序路径失败: %w", err)
	}
	if err := winapi.SetAutostart(winapi.DefaultRunSubkey, winapi.DefaultRunValueName, exePath, enabled); err != nil {
		return model.AppSettings{}, err
	}
	if a.tray != nil {
		a.tray.SetAutostartChecked(enabled)
	}
	settings, err := a.svc.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	settings.AutostartFlag = enabled
	return a.svc.SaveSettings(settings)
}

func (a *App) UpdateTheme(mode string) (model.AppSettings, error) {
	switch mode {
	case "light", "dark", "system":
	default:
		mode = "system"
	}
	settings, err := a.svc.GetSettings()
	if err != nil {
		return model.AppSettings{}, err
	}
	settings.ThemeMode = mode
	return a.svc.SaveSettings(settings)
}

func (a *App) ExportBackupDialog() (string, error) {
	raw, err := a.svc.ExportJSON()
	if err != nil {
		return "", err
	}
	defaultName := fmt.Sprintf("memoflow-backup-%s.json", time.Now().Format("20060102-1504"))
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出轻记数据备份",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON 备份文件 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || savePath == "" {
		return "", err
	}
	if err := os.WriteFile(savePath, raw, 0o600); err != nil {
		return "", fmt.Errorf("写入备份文件失败: %w", err)
	}
	return savePath, nil
}

func (a *App) ImportBackupDialog() (model.AppData, error) {
	openPath, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择轻记备份文件恢复",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON 备份文件 (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || openPath == "" {
		return model.AppData{}, err
	}
	raw, err := os.ReadFile(openPath)
	if err != nil {
		return model.AppData{}, fmt.Errorf("读取备份文件失败: %w", err)
	}
	return a.svc.ImportJSON(raw)
}

func (a *App) OpenDataDir() error {
	return exec.Command("explorer.exe", a.store.DataDir()).Start()
}
