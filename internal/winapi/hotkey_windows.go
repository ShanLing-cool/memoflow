//go:build windows

package winapi

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ModAlt      uint32 = 0x0001
	ModControl  uint32 = 0x0002
	ModShift    uint32 = 0x0004
	ModWin      uint32 = 0x0008
	ModNoRepeat uint32 = 0x4000

	wmHotkey       = 0x0312
	wmAppRegister  = 0x8001
	wmAppUnreg     = 0x8002
	wmAppQuit      = 0x8003
	pmNoRemove     = 0x0000
	hotkeySlotID   = 1
)

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procPeekMessageW     = user32.NewProc("PeekMessageW")
	procPostThreadMsgW   = user32.NewProc("PostThreadMessageW")
	procMessageBoxW      = user32.NewProc("MessageBoxW")
)

const mbIconError = 0x00000010

// ShowErrorBox displays a native Windows modal error dialog for fatal startup errors.
func ShowErrorBox(title, message string) {
	tPtr, _ := windows.UTF16PtrFromString(title)
	mPtr, _ := windows.UTF16PtrFromString(message)
	_, _, _ = procMessageBoxW.Call(0, uintptr(unsafe.Pointer(mPtr)), uintptr(unsafe.Pointer(tPtr)), mbIconError)
}

type winMSG struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

func ParseHotkey(spec string) (uint32, uint32, string, error) {
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return 0, 0, "", errors.New("快捷键不能为空")
	}

	parts := strings.Split(trimmed, "+")
	var mods uint32
	var modNames []string
	var mainKey string
	var vk uint32
	hasCtrl, hasAlt, hasShift := false, false, false

	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			return 0, 0, "", errors.New("快捷键格式无效，请重新录制组合键")
		}
		upper := strings.ToUpper(p)
		switch upper {
		case "CTRL", "CONTROL":
			if !hasCtrl {
				mods |= ModControl
				hasCtrl = true
			}
		case "ALT":
			if !hasAlt {
				mods |= ModAlt
				hasAlt = true
			}
		case "SHIFT":
			if !hasShift {
				mods |= ModShift
				hasShift = true
			}
		default:
			if mainKey != "" {
				return 0, 0, "", errors.New("快捷键只能包含一个主键")
			}
			parsedVK, normKey, ok := parseVirtualKey(upper)
			if !ok {
				return 0, 0, "", fmt.Errorf("不支持的按键：%s", p)
			}
			vk = parsedVK
			mainKey = normKey
		}
	}

	if mods == 0 {
		return 0, 0, "", errors.New("全局快捷键必须包含 Ctrl、Alt 或 Shift 修饰键")
	}
	if vk == 0 {
		return 0, 0, "", errors.New("请同时选择一个主键（如 Space、M、F1）")
	}

	if hasCtrl {
		modNames = append(modNames, "Ctrl")
	}
	if hasAlt {
		modNames = append(modNames, "Alt")
	}
	if hasShift {
		modNames = append(modNames, "Shift")
	}
	modNames = append(modNames, mainKey)
	return mods | ModNoRepeat, vk, strings.Join(modNames, "+"), nil
}

func parseVirtualKey(upper string) (uint32, string, bool) {
	if upper == "SPACE" {
		return 0x20, "Space", true
	}
	if len(upper) == 1 {
		ch := upper[0]
		if ch >= 'A' && ch <= 'Z' {
			return uint32(ch), upper, true
		}
		if ch >= '0' && ch <= '9' {
			return uint32(ch), upper, true
		}
	}
	if strings.HasPrefix(upper, "F") && len(upper) >= 2 && len(upper) <= 3 {
		n, err := strconv.Atoi(upper[1:])
		if err == nil && n >= 1 && n <= 12 {
			return uint32(0x70 + n - 1), fmt.Sprintf("F%d", n), true
		}
	}
	switch upper {
	case "ENTER":
		return 0x0D, "Enter", true
	case "TAB":
		return 0x09, "Tab", true
	case "INSERT":
		return 0x2D, "Insert", true
	case "HOME":
		return 0x24, "Home", true
	case "END":
		return 0x23, "End", true
	}
	return 0, "", false
}

type hotkeyReq struct {
	mods uint32
	vk   uint32
	resp chan error
}

type HotkeyManager struct {
	mu        sync.Mutex
	threadID  uint32
	closed    bool
	regCh     chan hotkeyReq
	unregCh   chan chan error
	doneCh    chan struct{}
	onTrigger func()
}

func NewHotkeyManager(onTrigger func()) *HotkeyManager {
	m := &HotkeyManager{
		regCh:     make(chan hotkeyReq, 1),
		unregCh:   make(chan chan error, 1),
		doneCh:    make(chan struct{}),
		onTrigger: onTrigger,
	}
	readyCh := make(chan uint32, 1)
	go m.loop(readyCh)
	m.threadID = <-readyCh
	return m
}

func (m *HotkeyManager) loop(readyCh chan<- uint32) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(m.doneCh)

	tid := windows.GetCurrentThreadId()
	var msg winMSG
	// Force creation of this thread's Win32 message queue before signaling ready.
	_, _, _ = procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmNoRemove)
	readyCh <- tid

	registered := false
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		switch msg.Message {
		case wmHotkey:
			if m.onTrigger != nil {
				go m.onTrigger()
			}
		case wmAppRegister:
			req := <-m.regCh
			if registered {
				_, _, _ = procUnregisterHotKey.Call(0, hotkeySlotID)
				registered = false
			}
			r1, _, callErr := procRegisterHotKey.Call(0, hotkeySlotID, uintptr(req.mods), uintptr(req.vk))
			if r1 == 0 {
				req.resp <- fmt.Errorf("快捷键已被其他程序占用（%v），请换一个组合键", callErr)
			} else {
				registered = true
				req.resp <- nil
			}
		case wmAppUnreg:
			resp := <-m.unregCh
			if registered {
				_, _, _ = procUnregisterHotKey.Call(0, hotkeySlotID)
				registered = false
			}
			resp <- nil
		case wmAppQuit:
			if registered {
				_, _, _ = procUnregisterHotKey.Call(0, hotkeySlotID)
				registered = false
			}
			return
		}
	}
}

func (m *HotkeyManager) Register(spec string) error {
	mods, vk, _, err := ParseHotkey(spec)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return errors.New("快捷键服务已关闭")
	}
	resp := make(chan error, 1)
	select {
	case m.regCh <- hotkeyReq{mods: mods, vk: vk, resp: resp}:
	case <-m.doneCh:
		return errors.New("快捷键服务已停止")
	}
	r1, _, callErr := procPostThreadMsgW.Call(uintptr(m.threadID), wmAppRegister, 0, 0)
	if r1 == 0 {
		select {
		case <-m.regCh:
		default:
		}
		return fmt.Errorf("通知快捷键线程失败：%v", callErr)
	}
	select {
	case err := <-resp:
		return err
	case <-m.doneCh:
		return errors.New("快捷键服务已停止")
	}
}

func (m *HotkeyManager) Unregister() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	resp := make(chan error, 1)
	select {
	case m.unregCh <- resp:
	case <-m.doneCh:
		return nil
	}
	r1, _, _ := procPostThreadMsgW.Call(uintptr(m.threadID), wmAppUnreg, 0, 0)
	if r1 == 0 {
		select {
		case <-m.unregCh:
		default:
		}
		return nil
	}
	select {
	case err := <-resp:
		return err
	case <-m.doneCh:
		return nil
	}
}

func (m *HotkeyManager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	tid := m.threadID
	m.mu.Unlock()

	_, _, _ = procPostThreadMsgW.Call(uintptr(tid), wmAppQuit, 0, 0)
	<-m.doneCh
}
