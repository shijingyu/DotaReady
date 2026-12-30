//go:build windows && amd64

package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user           = syscall.NewLazyDLL("user32.dll")
	kernel         = syscall.NewLazyDLL("kernel32.dll")
	gdi            = syscall.NewLazyDLL("gdi32.dll")
	getForeground  = user.NewProc("GetForegroundWindow")
	windowPID      = user.NewProc("GetWindowThreadProcessId")
	queryImage     = kernel.NewProc("QueryFullProcessImageNameW")
	iconic         = user.NewProc("IsIconic")
	clientRect     = user.NewProc("GetClientRect")
	clientToScreen = user.NewProc("ClientToScreen")
	getDC          = user.NewProc("GetDC")
	releaseDC      = user.NewProc("ReleaseDC")
	createDC       = gdi.NewProc("CreateCompatibleDC")
	deleteDC       = gdi.NewProc("DeleteDC")
	createDIB      = gdi.NewProc("CreateDIBSection")
	selectObject   = gdi.NewProc("SelectObject")
	deleteObject   = gdi.NewProc("DeleteObject")
	bitBlt         = gdi.NewProc("BitBlt")
	flush          = gdi.NewProc("GdiFlush")
	keyState       = user.NewProc("GetAsyncKeyState")
	sendInput      = user.NewProc("SendInput")
)

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }
type bitmapInfo struct {
	size               uint32
	width, height      int32
	planes, bits       uint16
	compression, bytes uint32
	xppm, yppm         int32
	colors, important  uint32
}

// Check the executable, not the window title. Never open the process for
// memory access, request elevation, or bring a background window forward.
func gameWindow() uintptr {
	h, _, _ := getForeground.Call()
	if h == 0 {
		return 0
	}
	if minimized, _, _ := iconic.Call(h); minimized != 0 {
		return 0
	}
	var pid uint32
	windowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return 0
	}
	p, err := syscall.OpenProcess(0x1000, false, pid) // PROCESS_QUERY_LIMITED_INFORMATION
	if err != nil {
		return 0
	}
	defer syscall.CloseHandle(p)
	var buf [2048]uint16
	n := uint32(len(buf))
	ok, _, _ := queryImage.Call(uintptr(p), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || !strings.EqualFold(filepath.Base(syscall.UTF16ToString(buf[:n])), "dota2.exe") {
		return 0
	}
	return h
}

type capture struct {
	dc, bitmap, old uintptr
	frame
}

func (c *capture) close() {
	if c.old != 0 {
		selectObject.Call(c.dc, c.old)
	}
	if c.bitmap != 0 {
		deleteObject.Call(c.bitmap)
	}
	if c.dc != 0 {
		deleteDC.Call(c.dc)
	}
	*c = capture{}
}

func (c *capture) prepare(screen uintptr, w, h int) bool {
	if c.w == w && c.h == h {
		return true
	}
	c.close()
	c.dc, _, _ = createDC.Call(screen)
	if c.dc == 0 {
		return false
	}
	info := bitmapInfo{size: 40, width: int32(w), height: -int32(h), planes: 1, bits: 32}
	var data *byte
	c.bitmap, _, _ = createDIB.Call(screen, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if c.bitmap == 0 || data == nil {
		c.close()
		return false
	}
	c.old, _, _ = selectObject.Call(c.dc, c.bitmap)
	if c.old == 0 {
		c.close()
		return false
	}
	c.frame = frame{w, h, unsafe.Slice(data, w*h*4)}
	return true
}

func (c *capture) grab(hwnd uintptr) bool {
	var r rect
	var origin point
	if ok, _, _ := clientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return false
	}
	if ok, _, _ := clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin))); ok == 0 {
		return false
	}
	width, height := int(r.right), int(r.bottom)
	if width < 320 || height < 200 || width > 32768 || height > 16384 {
		return false
	}
	// The exact dialog location varies by resolution. Keep a broad center
	// region but avoid the unrelated edges of ultra-wide displays.
	w, h := min(width*9/10, height*6/5), height*84/100
	if w*h > 40000000 {
		return false
	}
	x, y := int(origin.x)+(width-w)/2, int(origin.y)+(height-h)/2
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return false
	}
	defer releaseDC.Call(0, screen)
	if !c.prepare(screen, w, h) {
		return false
	}
	ok, _, _ := bitBlt.Call(c.dc, 0, 0, uintptr(w), uintptr(h), screen, uintptr(x), uintptr(y), 0x00CC0020)
	done, _, _ := flush.Call()
	return ok != 0 && done != 0
}

// Win64 INPUT is 40 bytes: an aligned 32-byte union after the type field.
type keyboardInput struct {
	kind, pad        uint32
	vk, scan         uint16
	flags, timestamp uint32
	extra            uintptr
	reserved         [8]byte
}

func keysBusy() bool {
	for _, vk := range []uintptr{0x0d, 0x10, 0x11, 0x12, 0x5b, 0x5c} {
		key, _, _ := keyState.Call(vk)
		if key&0x8000 != 0 {
			return true
		}
	}
	return false
}

func enter() bool {
	keys := [2]keyboardInput{{kind: 1, vk: 13, scan: 0x1c}, {kind: 1, vk: 13, scan: 0x1c, flags: 2}}
	size := unsafe.Sizeof(keys[0])
	n, _, _ := sendInput.Call(2, uintptr(unsafe.Pointer(&keys[0])), size)
	if n == 1 {
		sendInput.Call(1, uintptr(unsafe.Pointer(&keys[1])), size)
	}
	return n == 2
}

// Called by the UI timer. Capture, transition and input share its thread with
// WM_HOTKEY; there is no independent worker that can fire after a stop.
func (a *app) tick() {
	if !a.running {
		return
	}
	window := gameWindow()
	if window == 0 {
		a.gate.interrupt()
		a.capture.close()
		a.status("等待游戏", "请将 Dota 2 切换到前台。")
		return
	}
	if !a.capture.grab(window) {
		a.gate.interrupt()
		a.status("截图失败", "请尝试无边框窗口模式。")
		return
	}
	score, visible := a.capture.detect()
	if !visible {
		a.gate.interrupt()
		a.status("画面过暗", "如果持续黑屏，请使用无边框窗口模式。")
		return
	}
	now := time.Now()
	hit := score >= threshold
	ready := a.gate.observe(now, window, hit)
	switch {
	case !hit:
		a.status("监控中", "正在查找绿色的“接受”按钮。")
	case !a.gate.sent.IsZero():
		a.status("已按回车", "等待弹窗消失，不会重复按键。")
	case !ready:
		a.status("正在确认", "已发现按钮，正在复核画面。")
	case keysBusy():
		a.status("等待松键", "请松开回车、Ctrl、Alt、Shift 或 Windows 键。")
	case gameWindow() != window:
		a.gate.interrupt()
	case !enter():
		a.stop()
		a.status("发送失败", "已停止，请检查游戏与工具的权限是否一致。")
	default:
		a.gate.sent = now
		a.last = now.Format("15:04:05") + "   已发送回车"
		a.status("已按回车", "等待弹窗消失，不会重复按键。")
	}
}
