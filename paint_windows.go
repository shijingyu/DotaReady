//go:build windows && amd64

package main

import "unsafe"

const clientW, clientH = 436, 350

var (
	beginPaint    = user.NewProc("BeginPaint")
	endPaint      = user.NewProc("EndPaint")
	drawText      = user.NewProc("DrawTextW")
	focusRect     = user.NewProc("DrawFocusRect")
	createFont    = gdi.NewProc("CreateFontW")
	textColor     = gdi.NewProc("SetTextColor")
	setBackground = gdi.NewProc("SetBkMode")
	brushColor    = gdi.NewProc("SetDCBrushColor")
	stock         = gdi.NewProc("GetStockObject")
	roundRect     = gdi.NewProc("RoundRect")
	ellipse       = gdi.NewProc("Ellipse")
)

type paintStruct struct {
	dc              uintptr
	erase           int32
	area            rect
	restore, update int32
	reserved        [32]byte
}

type drawItem struct {
	kind, id, item, action, state uint32
	hwnd, dc                      uintptr
	area                          rect
	data                          uintptr
}

func (a *app) makeFonts() {
	for i, s := range [][2]int{{13, 400}, {16, 400}, {14, 600}, {26, 700}, {17, 600}} {
		a.fonts[i], _, _ = createFont.Call(uintptr(-px(s[0])), 0, 0, 0, uintptr(s[1]), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u("Microsoft YaHei UI"))))
	}
}

type canvas uintptr

func colorRef(rgb uintptr) uintptr { return rgb>>16 | rgb&0xff00 | (rgb&255)<<16 }

func (c canvas) shape(x, y, w, h, r int, color uintptr) {
	dc := uintptr(c)
	brush, _, _ := stock.Call(18) // DC_BRUSH
	pen, _, _ := stock.Call(8)    // NULL_PEN
	oldBrush, _, _ := selectObject.Call(dc, brush)
	oldPen, _, _ := selectObject.Call(dc, pen)
	brushColor.Call(dc, colorRef(color))
	if r < 0 {
		ellipse.Call(dc, uintptr(px(x)), uintptr(px(y)), uintptr(px(x+w)), uintptr(px(y+h)))
	} else {
		roundRect.Call(dc, uintptr(px(x)), uintptr(px(y)), uintptr(px(x+w)), uintptr(px(y+h)), uintptr(px(r*2)), uintptr(px(r*2)))
	}
	selectObject.Call(dc, oldBrush)
	selectObject.Call(dc, oldPen)
}

func (c canvas) label(x, y, w, h int, align, font, color uintptr, text string) {
	dc := uintptr(c)
	old, _, _ := selectObject.Call(dc, font)
	setBackground.Call(dc, 1)
	textColor.Call(dc, colorRef(color))
	area := rect{px(x), px(y), px(x + w), px(y + h)}
	drawText.Call(dc, uintptr(unsafe.Pointer(u(text))), ^uintptr(0), uintptr(unsafe.Pointer(&area)), 0x824|align)
	selectObject.Call(dc, old)
}

func (a *app) paint(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := beginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	defer endPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	c := canvas(dc)
	c.shape(0, 0, clientW, clientH, 0, 0xf4f7f9)
	c.shape(20, 18, 396, 118, 15, 0x142d37)
	c.label(40, 31, 210, 21, 0, a.fonts[2], 0x87e3ce, "DOTA 2   /   自动接受")
	status, dot := "未开启", uintptr(0xb7c5cb)
	if a.running {
		status, dot = "已开启", 0x5de6bc
	}
	c.shape(333, 37, 9, 9, -1, dot)
	c.label(348, 30, 48, 22, 2, a.fonts[0], dot, status)
	c.label(39, 55, 357, 38, 0, a.fonts[3], 0xffffff, a.state)
	c.label(40, 96, 361, 23, 0, a.fonts[0], 0xc6d7dc, a.detail)
	c.label(26, 155, 202, 32, 0, a.fonts[1], 0x192f39, "全局快捷键")
	c.shape(26, 198, 384, 1, 0, 0xdce4e8)
	c.label(26, 206, 166, 33, 0, a.fonts[1], 0x192f39, "上次操作")
	c.label(174, 206, 236, 33, 2, a.fonts[1], 0x506673, a.last)
	c.label(8, 312, 420, 28, 1, a.fonts[0], 0x536874, "仅在 Dota 2 位于前台时识别，可最小化本工具。")
}

func (a *app) paintButton(item *drawItem) {
	color, text := uintptr(0x007663), "开始监控"
	if a.running {
		color, text = 0xa13934, "停止监控"
	}
	if item.state&1 != 0 {
		color = 0x243f49
	}
	c := canvas(item.dc)
	c.shape(0, 0, 396, 52, 0, 0xf4f7f9)
	c.shape(0, 0, 396, 52, 10, color)
	c.label(0, 0, 396, 52, 1, a.fonts[4], 0xffffff, text)
	if item.state&0x10 != 0 && item.state&0x200 == 0 {
		area := rect{px(7), px(6), px(389), px(46)}
		focusRect.Call(item.dc, uintptr(unsafe.Pointer(&area)))
	}
}
