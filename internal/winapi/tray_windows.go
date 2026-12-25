//go:build windows

package winapi

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wmDestroy          = 0x0002
	wmClose            = 0x0010
	wmCommand          = 0x0111
	wmLButtonUp        = 0x0202
	wmLButtonDblClk    = 0x0203
	wmRButtonUp        = 0x0205
	wmTrayCallback     = 0x8020
	nimAdd             = 0x00000000
	nimDelete          = 0x00000002
	nifMessage         = 0x00000001
	nifIcon            = 0x00000002
	nifTip             = 0x00000004
	mfString           = 0x00000000
	mfSeparator        = 0x00000800
	mfChecked          = 0x00000008
	mfUnchecked        = 0x00000000
	tpmLeftAlign       = 0x0000
	tpmBottomAlign     = 0x0020
	tpmRightButton     = 0x0002
	imageIcon          = 1
	lrLoadFromFile     = 0x00000010
	lrDefaultSize      = 0x00000040
	idiApplication     = 32512
	menuIDShow         = 1001
	menuIDQuickCapture = 1002
	menuIDAutostart    = 1003
	menuIDQuit         = 1004
)

var (
	shell32                = windows.NewLazySystemDLL("shell32.dll")
	kernel32               = windows.NewLazySystemDLL("kernel32.dll")
	procShellNotifyIconW   = shell32.NewProc("Shell_NotifyIconW")
	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procDispatchMessageW   = user32.NewProc("DispatchMessageW")
	procTranslateMessage   = user32.NewProc("TranslateMessage")
	procPostQuitMessage    = user32.NewProc("PostQuitMessage")
	procPostMessageW       = user32.NewProc("PostMessageW")
	procCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	procAppendMenuW        = user32.NewProc("AppendMenuW")
	procDestroyMenu        = user32.NewProc("DestroyMenu")
	procTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	procSetForegroundWnd   = user32.NewProc("SetForegroundWindow")
	procGetForegroundWnd   = user32.NewProc("GetForegroundWindow")
	procFindWindowW        = user32.NewProc("FindWindowW")
	procIsWindowVisible    = user32.NewProc("IsWindowVisible")
	procGetCursorPos       = user32.NewProc("GetCursorPos")
	procLoadImageW            = user32.NewProc("LoadImageW")
	procLoadIconW             = user32.NewProc("LoadIconW")
	procDestroyIcon           = user32.NewProc("DestroyIcon")
	procRegisterWindowMsgW    = user32.NewProc("RegisterWindowMessageW")
	procGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")
	activeTrayMu              sync.RWMutex
	activeTrayInstance        *Tray
)

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type winPoint struct {
	X, Y int32
}

type TrayCallbacks struct {
	OnToggleWindow   func()
	OnQuickCapture   func()
	OnToggleAutostart func(nextEnabled bool)
	OnQuit           func()
}

type Tray struct {
	hwnd              uintptr
	hIcon             uintptr
	iconTempPath      string
	nid               notifyIconDataW
	taskbarCreatedMsg uint32
	callbacks         TrayCallbacks
	autostartChecked  atomic.Bool
	closed            atomic.Bool
	doneCh            chan struct{}
}

func NewTray(tooltip string, iconBytes []byte, autostart bool, callbacks TrayCallbacks) (*Tray, error) {
	t := &Tray{
		callbacks: callbacks,
		doneCh:    make(chan struct{}),
	}
	t.autostartChecked.Store(autostart)

	readyCh := make(chan error, 1)
	go t.run(tooltip, iconBytes, readyCh)
	if err := <-readyCh; err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tray) SetAutostartChecked(checked bool) {
	t.autostartChecked.Store(checked)
}

func (t *Tray) Close() {
	if !t.closed.CompareAndSwap(false, true) {
		return
	}
	if t.hwnd != 0 {
		_, _, _ = procPostMessageW.Call(t.hwnd, wmClose, 0, 0)
	}
	<-t.doneCh
}

func (t *Tray) loadIcon(iconBytes []byte) uintptr {
	if len(iconBytes) > 0 {
		tmpPath := filepath.Join(os.TempDir(), fmt.Sprintf("memoflow_tray_%d.ico", os.Getpid()))
		if err := os.WriteFile(tmpPath, iconBytes, 0o600); err == nil {
			t.iconTempPath = tmpPath
			p, _ := windows.UTF16PtrFromString(tmpPath)
			h, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
			if h != 0 {
				return h
			}
		}
	}
	h, _, _ := procLoadIconW.Call(0, idiApplication)
	return h
}

func (t *Tray) run(tooltip string, iconBytes []byte, readyCh chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.doneCh)

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := windows.UTF16PtrFromString("MemoFlowTrayWindowClass")
	wndName, _ := windows.UTF16PtrFromString("MemoFlowTrayHost")

	activeTrayMu.Lock()
	activeTrayInstance = t
	activeTrayMu.Unlock()
	defer func() {
		activeTrayMu.Lock()
		if activeTrayInstance == t {
			activeTrayInstance = nil
		}
		activeTrayMu.Unlock()
	}()

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(trayWndProc),
		HInstance:     hInst,
		LpszClassName: className,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(wndName)),
		0, 0, 0, 0, 0, 0, 0, hInst, 0,
	)
	if hwnd == 0 {
		readyCh <- fmt.Errorf("创建托盘消息窗口失败: %v", err)
		return
	}
	t.hwnd = hwnd
	t.hIcon = t.loadIcon(iconBytes)
	tbName, _ := windows.UTF16PtrFromString("TaskbarCreated")
	tbMsg, _, _ := procRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(tbName)))
	t.taskbarCreatedMsg = uint32(tbMsg)

	t.nid = notifyIconDataW{
		CbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:             hwnd,
		UID:              1,
		UFlags:           nifMessage | nifIcon | nifTip,
		UCallbackMessage: wmTrayCallback,
		HIcon:            t.hIcon,
	}
	tipUTF16, _ := windows.UTF16FromString(tooltip)
	copy(t.nid.SzTip[:len(t.nid.SzTip)-1], tipUTF16)

	r1, _, notifyErr := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
	if r1 == 0 {
		if t.hIcon != 0 && t.iconTempPath != "" {
			_, _, _ = procDestroyIcon.Call(t.hIcon)
			_ = os.Remove(t.iconTempPath)
		}
		_, _, _ = procDestroyWindow.Call(hwnd)
		readyCh <- fmt.Errorf("添加系统托盘图标失败: %v", notifyErr)
		return
	}

	readyCh <- nil

	var msg winMSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}

	_, _, _ = procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&t.nid)))
	if t.hIcon != 0 && t.iconTempPath != "" {
		_, _, _ = procDestroyIcon.Call(t.hIcon)
		_ = os.Remove(t.iconTempPath)
	}
}

func (t *Tray) showContextMenu() {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	appendItem := func(flags uintptr, id uintptr, text string) {
		var p *uint16
		if text != "" {
			p, _ = windows.UTF16PtrFromString(text)
		}
		_, _, _ = procAppendMenuW.Call(hMenu, flags, id, uintptr(unsafe.Pointer(p)))
	}

	appendItem(mfString, menuIDShow, "显示 / 隐藏轻记")
	appendItem(mfString, menuIDQuickCapture, "快速新建备忘")
	appendItem(mfSeparator, 0, "")
	autoFlags := uintptr(mfString | mfUnchecked)
	if t.autostartChecked.Load() {
		autoFlags = uintptr(mfString | mfChecked)
	}
	appendItem(autoFlags, menuIDAutostart, "开机自动启动")
	appendItem(mfSeparator, 0, "")
	appendItem(mfString, menuIDQuit, "退出轻记")

	var pt winPoint
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	_, _, _ = procSetForegroundWnd.Call(t.hwnd)
	_, _, _ = procTrackPopupMenu.Call(
		hMenu,
		tpmLeftAlign|tpmBottomAlign|tpmRightButton,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		t.hwnd,
		0,
	)
	// Per Microsoft Q135788: post WM_NULL so dismissing menu by clicking outside works reliably.
	_, _, _ = procPostMessageW.Call(t.hwnd, 0, 0, 0)
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	activeTrayMu.RLock()
	t := activeTrayInstance
	activeTrayMu.RUnlock()

	if t != nil && t.taskbarCreatedMsg != 0 && msg == t.taskbarCreatedMsg {
		_, _, _ = procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&t.nid)))
		return 0
	}

	switch msg {
	case wmTrayCallback:
		if t == nil {
			break
		}
		switch uint32(lParam) {
		case wmLButtonUp:
			if t.callbacks.OnToggleWindow != nil {
				go t.callbacks.OnToggleWindow()
			}
		case wmRButtonUp:
			t.showContextMenu()
		}
		return 0
	case wmCommand:
		if t == nil {
			break
		}
		switch uint32(wParam & 0xFFFF) {
		case menuIDShow:
			if t.callbacks.OnToggleWindow != nil {
				go t.callbacks.OnToggleWindow()
			}
		case menuIDQuickCapture:
			if t.callbacks.OnQuickCapture != nil {
				go t.callbacks.OnQuickCapture()
			}
		case menuIDAutostart:
			next := !t.autostartChecked.Load()
			t.autostartChecked.Store(next)
			if t.callbacks.OnToggleAutostart != nil {
				go t.callbacks.OnToggleAutostart(next)
			}
		case menuIDQuit:
			if t.callbacks.OnQuit != nil {
				go t.callbacks.OnQuit()
			}
		}
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

// IsWindowTitleForeground reports whether a top-level window with exact title is visible and foreground.
func IsWindowTitleForeground(title string) bool {
	p, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return false
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(p)))
	if hwnd == 0 {
		return false
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis == 0 {
		return false
	}
	fg, _, _ := procGetForegroundWnd.Call()
	return fg == hwnd
}

// FocusWindowByTitle brings a top-level window with exact title to the foreground.
func FocusWindowByTitle(title string) {
	p, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(p)))
	if hwnd != 0 {
		_, _, _ = procSetForegroundWnd.Call(hwnd)
	}
}
