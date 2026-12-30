package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"math"
)

//go:embed accept.png
var reference []byte

// A top-down, tightly packed Windows BGRX bitmap. No frame is written to disk.
type frame struct {
	w, h   int
	pixels []byte
}

func (f frame) rgb(x, y int) (r, g, b int) {
	i := (y*f.w + x) * 4
	p := f.pixels[i : i+3]
	return int(p[2]), int(p[1]), int(p[0])
}

func green(r, g, b int) bool {
	return g >= 38 && g < 210 && g-r >= 13 && g-b >= 5 && b >= r-6 && g-r < 105
}

func white(r, g, b int) bool {
	return min(r, g, b) >= 151 && max(r, g, b)-min(r, g, b) < 43
}

const cols, rows = 32, 16

type glyph [rows + 1][cols + 1]float64

// Accumulate the white strokes into a soft grid in text-relative coordinates.
// Normalizing the ink bounds, not the screen resolution, handles HUD scaling.
func (f frame) signature(area image.Rectangle) (glyph, image.Rectangle) {
	var s glyph
	left, top, right, bottom := area.Max.X, area.Max.Y, 0, 0
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if white(f.rgb(x, y)) {
				left, top, right, bottom = min(left, x), min(top, y), max(right, x+1), max(bottom, y+1)
			}
		}
	}
	if right-left < 20 || bottom-top < 10 {
		return s, image.Rectangle{}
	}
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			if !white(f.rgb(x, y)) {
				continue
			}
			a := (float64(x-left) + .5) * cols / float64(right-left)
			b := (float64(y-top) + .5) * rows / float64(bottom-top)
			i, j := int(a), int(b)
			u, v := a-float64(i), b-float64(j)
			s[j][i] += (1 - u) * (1 - v)
			s[j][i+1] += u * (1 - v)
			s[j+1][i] += (1 - u) * v
			s[j+1][i+1] += u * v
		}
	}
	return s, image.Rect(left, top, right, bottom)
}

func referenceGlyph() glyph {
	im, err := png.Decode(bytes.NewReader(reference))
	if err != nil {
		panic(err)
	}
	f := frame{475, 151, make([]byte, 475*151*4)}
	for y := range f.h {
		for x := range f.w {
			r, g, b, _ := im.At(x, y).RGBA()
			i := (y*f.w + x) * 4
			f.pixels[i], f.pixels[i+1], f.pixels[i+2] = byte(b>>8), byte(g>>8), byte(r>>8)
		}
	}
	s, _ := f.signature(image.Rect(170, 40, 300, 110))
	return s
}

var target = referenceGlyph()

func similarity(s *glyph) float64 {
	var dot, aa, bb float64
	for y := range s {
		for x, a := range s[y] {
			b := target[y][x]
			dot += a * b
			aa += a * a
			bb += b * b
		}
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return dot / math.Sqrt(aa*bb)
}

const threshold = .86

// Locate long horizontal green spans with light lettering. Reject implausible
// geometry before comparing the much more distinctive two-character mask.
func (f frame) detect() (float64, bool) {
	best, visible := 0.0, false
	var previous image.Rectangle
	for y := 1; y < f.h; y += 3 {
		start, ink, greens := -1, 0, 0
		for x := 0; x <= f.w; x++ {
			if x < f.w {
				r, g, b := f.rgb(x, y)
				if g > 15 || r > 15 || b > 15 {
					visible = true
				}
				if green(r, g, b) {
					if start < 0 {
						start = x
					}
					greens++
					continue
				}
				// Includes antialiasing between the green fill and white ink.
				if start >= 0 && g >= 95 && g+12 >= r && g+12 >= b && b+12 >= r {
					if white(r, g, b) {
						ink++
					}
					continue
				}
			}
			if start < 0 {
				continue
			}
			w := x - start
			if w >= 115 && ink >= 2 && greens*10 >= w*7 && !image.Pt(start+w/2, y).In(previous) {
				rect := f.buttonBounds(start, y, w)
				if !rect.Empty() {
					previous = rect
					area := rect.Inset(rect.Dy() / 12)
					area.Min.X = start + w/3
					area.Max.X = x - w/3
					s, box := f.signature(area)
					tw, th := box.Dx()*100/w, box.Dy()*100/rect.Dy()
					cx, cy := (box.Min.X+box.Max.X)/2, (box.Min.Y+box.Max.Y)/2
					if tw >= 16 && tw <= 28 && th >= 37 && th <= 69 &&
						cx >= start+w*45/100 && cx <= start+w*55/100 &&
						cy >= rect.Min.Y+rect.Dy()/3 && cy <= rect.Max.Y-rect.Dy()/3 {
						best = max(best, similarity(&s))
						if best >= threshold {
							return best, true
						}
					}
				}
			}
			start, ink, greens = -1, 0, 0
		}
	}
	return best, visible
}

func (f frame) buttonBounds(left, y, w int) image.Rectangle {
	side := func(row int) bool {
		return green(f.rgb(left+w/4, row)) && green(f.rgb(left+w*3/4, row))
	}
	if !side(y) {
		return image.Rectangle{}
	}
	top, bot := y, y+1
	for top > 0 && y-top < w/3 && side(top-1) {
		top--
	}
	for bot < f.h && bot-y < w/3 && side(bot) {
		bot++
	}
	if h := bot - top; h*100 < w*15 || h*100 > w*25 {
		return image.Rectangle{}
	}
	return image.Rect(left, top, left+w, bot)
}
