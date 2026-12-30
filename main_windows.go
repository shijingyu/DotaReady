//go:build windows && amd64

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"
)

const (
	title       = "Dota 2 自动接受"
	comboID     = 101
	buttonID    = 102
	timerID     = 103
	defaultKey  = 9 // zero-based F10
	keyCount    = 22
	windowStyle = 0x02CA0000 // WS_CLIPCHILDREN | CAPTION | SYSMENU | MINIMIZEBOX
)

var (
	instanceProc     = kernel.NewProc("GetModuleHandleW")
	createMutex      = kernel.NewProc("CreateMutexW")
	copyMemory       = kernel.NewProc("RtlMoveMemory")
	createWindow     = user.NewProc("CreateWindowExW")
	defProc          = user.NewProc("DefWindowProcW")
	registerClass    = user.NewProc("RegisterClassExW")
	adjustRect       = user.NewProc("AdjustWindowRectEx")
	loadCursor       = user.NewProc("LoadCursorW")
	loadIcon         = user.NewProc("LoadIconW")
	showWindow       = user.NewProc("ShowWindow")
	updateWindow     = user.NewProc("UpdateWindow")
	getMessage       = user.NewProc("GetMessageW")
	dialogMessage    = user.NewProc("IsDialogMessageW")
	translateMessage = user.NewProc("TranslateMessage")
	dispatchMessage  = user.NewProc("DispatchMessageW")
	sendMessage      = user.NewProc("SendMessageW")
	messageBox       = user.NewProc("MessageBoxW")
	postQuit         = user.NewProc("PostQuitMessage")
	invalidate       = user.NewProc("InvalidateRect")
	setText          = user.NewProc("SetWindowTextW")
	setTimer         = user.NewProc("SetTimer")
	killTimer        = user.NewProc("KillTimer")
	registerKey      = user.NewProc("RegisterHotKey")
	unregisterKey    = user.NewProc("UnregisterHotKey")
	systemParams     = user.NewProc("SystemParametersInfoW")
	getDPI           = user.NewProc("GetDpiForSystem")
)

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background uintptr
	menu, name                         *uint16
	smallIcon                          uintptr
}

type message struct {
	hwnd    uintptr
	id      uint32
	w, l    uintptr
	time    uint32
	pt      point
	private uint32
}

type app struct {
	instance, hwnd, combo, button uintptr
	key                           int
	running                       bool
	state, detail, last           string
	fonts                         [5]uintptr
	capture                       capture
	gate                          gate
}

var ui = app{key: -1, state: "已停止", last: "尚未发送"}
var dpi = 96

func px(n int) int32     { return int32((n*dpi + 48) / 96) }
func u(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func alert(text string) {
	messageBox.Call(ui.hwnd, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u(title))), 0x30)
}

func keyName(i int) string {
	if i < 0 {
		return "未绑定"
	}
	k := "F" + strconv.Itoa(i%11+1)
	if i >= 11 {
		k = "Ctrl + " + k
	}
	return k
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "DotaReady", "hotkey.txt")
}

func readKey() int {
	b, err := os.ReadFile(configPath())
	if err != nil {
		return defaultKey
	}
	i, err := strconv.Atoi(string(b))
	if err != nil || i < 0 || i >= keyCount {
		return defaultKey
	}
	return i
}

func (a *app) bind(i int, save bool) {
	if i < 0 || i >= keyCount || i == a.key {
		return
	}
	// Each key has its own ID. Register first, so a conflict leaves the
	// previously selected shortcut active and stale notifications harmless.
	mods := uintptr(0x4000) // MOD_NOREPEAT
	if i >= 11 {
		mods |= 2
	}
	ok, _, _ := registerKey.Call(a.hwnd, uintptr(i+1), mods, uintptr(0x70+i%11))
	if ok == 0 {
		sendMessage.Call(a.combo, 0x14e, uintptr(a.key), 0)
		if a.key < 0 {
			a.status("未绑定快捷键", "请选择其他按键，或直接使用下方按钮。")
		}
		alert(keyName(i) + " 注册失败，可能已被占用。请选择其他快捷键。")
		return
	}
	if a.key >= 0 {
		unregisterKey.Call(a.hwnd, uintptr(a.key+1))
	}
	a.key = i
	sendMessage.Call(a.combo, 0x14e, uintptr(i), 0)
	if !a.running {
		a.idle()
	}
	if save {
		path := configPath()
		if path == "" || os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, []byte(strconv.Itoa(i)), 0600) != nil {
			alert("快捷键已生效，但无法保存。下次打开时请重新设置。")
		}
	}
}

func (a *app) status(state, detail string) {
	if a.state == state && a.detail == detail {
		return
	}
	a.state, a.detail = state, detail
	setText.Call(a.hwnd, uintptr(unsafe.Pointer(u(title+"  ·  "+state))))
	invalidate.Call(a.hwnd, 0, 0)
}

func (a *app) idle() {
	if a.key < 0 {
		a.status("已停止", "点击下方按钮开始监控。")
	} else {
		a.status("已停止", "按 "+keyName(a.key)+" 或点击下方按钮开始监控。")
	}
}

func (a *app) stop() {
	killTimer.Call(a.hwnd, timerID)
	a.running = false
	a.capture.close()
	a.gate.interrupt()
	a.idle()
	setText.Call(a.button, uintptr(unsafe.Pointer(u("开始监控"))))
	invalidate.Call(a.button, 0, 0)
}

func (a *app) toggle() {
	if a.running {
		a.stop()
		return
	}
	ok, _, _ := setTimer.Call(a.hwnd, timerID, 250, 0)
	if ok == 0 {
		alert("无法启动监控计时器，请重新打开工具。")
		return
	}
	a.running = true
	a.status("监控已开启", "正在检查前台游戏窗口。")
	setText.Call(a.button, uintptr(unsafe.Pointer(u("停止监控"))))
	invalidate.Call(a.button, 0, 0)
	a.tick()
}

func wndProc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x0312: // WM_HOTKEY
		if ui.key >= 0 && w == uintptr(ui.key+1) {
			ui.toggle()
		}
	case 0x0113: // WM_TIMER
		if w == timerID {
			ui.tick()
		}
	case 0x0111: // WM_COMMAND
		switch {
		case w&0xffff == buttonID && w>>16 == 0:
			ui.toggle()
		case w&0xffff == comboID && w>>16 == 1:
			i, _, _ := sendMessage.Call(ui.combo, 0x147, 0, 0)
			ui.bind(int(i), true)
		}
	case 0x0014:
		return 1 // WM_ERASEBKGND
	case 0x000f:
		ui.paint(h)
	case 0x002b: // WM_DRAWITEM
		if w == buttonID && l != 0 {
			// LPARAM points to a DRAWITEMSTRUCT owned by the sender.
			var item drawItem
			copyMemory.Call(uintptr(unsafe.Pointer(&item)), l, unsafe.Sizeof(item))
			ui.paintButton(&item)
			return 1
		}
	case 0x0002: // WM_DESTROY
		if ui.key >= 0 {
			unregisterKey.Call(h, uintptr(ui.key+1))
		}
		ui.capture.close()
		postQuit.Call(0)
	default:
		r, _, _ := defProc.Call(h, msg, w, l)
		return r
	}
	return 0
}

func (a *app) create() bool {
	a.instance, _, _ = instanceProc.Call(0)
	class := windowClass{instance: a.instance, proc: syscall.NewCallback(wndProc), name: u("DotaReadyWindow")}
	class.size = uint32(unsafe.Sizeof(class))
	class.icon, _, _ = loadIcon.Call(a.instance, 2)
	class.cursor, _, _ = loadCursor.Call(0, 32512)
	if ok, _, _ := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 {
		return false
	}
	bounds := rect{0, 0, px(clientW), px(clientH)}
	adjustRect.Call(uintptr(unsafe.Pointer(&bounds)), windowStyle, 0, 0)
	w, h := bounds.right-bounds.left, bounds.bottom-bounds.top
	var work rect
	systemParams.Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	x, y := max(work.left, (work.left+work.right-w)/2), max(work.top, (work.top+work.bottom-h)/2)
	a.hwnd, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(class.name)), uintptr(unsafe.Pointer(u(title))), windowStyle,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, a.instance, 0)
	if a.hwnd == 0 {
		return false
	}
	a.makeFonts()
	control := func(kind, label string, style, id uintptr, x, y, w, h int) uintptr {
		hwnd, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(u(kind))), uintptr(unsafe.Pointer(u(label))), 0x50010000|style,
			uintptr(px(x)), uintptr(px(y)), uintptr(px(w)), uintptr(px(h)), a.hwnd, id, a.instance, 0)
		sendMessage.Call(hwnd, 0x30, a.fonts[1], 0)
		return hwnd
	}
	a.combo = control("COMBOBOX", "", 0x00200003, comboID, 237, 156, 174, 340)
	a.button = control("BUTTON", "开始监控", 0xb, buttonID, 20, 252, 396, 52)
	if a.combo == 0 || a.button == 0 {
		return false
	}
	for i := range keyCount {
		sendMessage.Call(a.combo, 0x143, 0, uintptr(unsafe.Pointer(u(keyName(i)))))
	}
	sendMessage.Call(a.combo, 0x153, ^uintptr(0), uintptr(px(26)))
	a.bind(readKey(), false)
	showWindow.Call(a.hwnd, 5)
	updateWindow.Call(a.hwnd)
	return true
}

func main() {
	runtime.LockOSThread()
	mutex, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(u(`Local\DotaReady_SingleInstance_v1`))))
	if mutex == 0 || err == syscall.ERROR_ALREADY_EXISTS {
		alert("工具已在运行或无法创建实例，请检查任务栏。")
		return
	}
	defer syscall.CloseHandle(syscall.Handle(mutex))
	if getDPI.Find() == nil {
		if v, _, _ := getDPI.Call(); v >= 96 {
			dpi = int(v)
		}
	}
	if !ui.create() {
		alert("初始化窗口失败。请使用 Windows 10 / 11 64 位系统。")
		return
	}
	var m message
	for {
		ok, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ok) <= 0 {
			break
		}
		if m.id >= 0x100 && m.id <= 0x109 {
			if handled, _, _ := dialogMessage.Call(ui.hwnd, uintptr(unsafe.Pointer(&m))); handled != 0 {
				continue
			}
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	for _, font := range ui.fonts {
		deleteObject.Call(font)
	}
}
