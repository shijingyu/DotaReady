package main

import (
	"bytes"
	"image/png"
	"math"
	"testing"
	"time"
)

func example(t testing.TB, scale, gain float64, change string) frame {
	im, err := png.Decode(bytes.NewReader(reference))
	if err != nil {
		t.Fatal(err)
	}
	w, h := int(475*scale), int(151*scale)
	f := frame{w + 204, h + 307, make([]byte, (w+204)*(h+307)*4)}
	for y := range h {
		for x := range w {
			a, b := (float64(x)+.5)/scale-.5, (float64(y)+.5)/scale-.5
			if change == "swap" && a >= 186 && a < 282 {
				if a < 234 {
					a += 48
				} else {
					a -= 48
				}
			}
			if change == "mirror" {
				a = 474 - a
			}
			if change == "blank" && a > 184 && a < 285 {
				a = 155
			}
			i, j := int(math.Floor(a)), int(math.Floor(b))
			var color [3]float64
			for _, u := range []int{i, i + 1} {
				for _, v := range []int{j, j + 1} {
					r, g, bv, _ := im.At(u, v).RGBA()
					weight := (1 - math.Abs(a-float64(u))) * (1 - math.Abs(b-float64(v))) * gain / 257
					for c, k := range []uint32{bv, g, r} {
						color[c] += float64(k) * weight
					}
				}
			}
			if change == "gray" {
				color[0], color[2] = color[1], color[1]
			}
			if change == "block" && a > 190 && a < 280 && b > 52 && b < 96 {
				color = [3]float64{255, 255, 255}
			}
			for c, val := range color {
				f.pixels[((y+193)*f.w+87+x)*4+c] = byte(min(255, math.Round(val)))
			}
		}
	}
	return f
}

func TestScale(t *testing.T) {
	for _, scale := range []float64{.33, .4, .5, .6, .67, .75, .8, .9, 1, 1.1, 1.25, 1.5, 1.78, 2, 2.5} {
		score, visible := example(t, scale, 1, "").detect()
		t.Logf("scale %.2f: %.3f", scale, score)
		if !visible || score < threshold {
			t.Errorf("missed scale %.2f", scale)
		}
	}
	for _, gain := range []float64{.8, 1.2} {
		if score, _ := example(t, 1, gain, "").detect(); score < threshold {
			t.Errorf("gain %.1f: %.3f", gain, score)
		}
	}
}

func TestReject(t *testing.T) {
	for _, change := range []string{"swap", "gray", "mirror", "blank", "block"} {
		score, _ := example(t, 1, 1, change).detect()
		t.Logf("%s: %.3f", change, score)
		if score >= threshold {
			t.Errorf("false positive on %s", change)
		}
	}
	if score, visible := (frame{500, 200, make([]byte, 500*200*4)}).detect(); visible || score != 0 {
		t.Fatal("black frame")
	}
}

func TestGate(t *testing.T) {
	g := gate{}
	t0 := time.Now()
	sample := func(ms int, win uintptr, hit, want bool) {
		t.Helper()
		now := t0.Add(time.Duration(ms) * time.Millisecond)
		if got := g.observe(now, win, hit); got != want {
			t.Fatalf("at %dms: got %v", ms, got)
		}
		if want {
			g.sent = now
		}
	}
	sample(0, 1, true, false)
	sample(250, 2, true, false)
	sample(500, 2, false, false)
	sample(750, 2, true, false)
	sample(1900, 2, true, false)
	sample(2150, 2, true, true)
	sample(2400, 2, true, false)
	g.interrupt()
	sample(8600, 2, true, false)
	sample(8850, 2, true, false)
	sample(9100, 2, false, false)
	sample(9350, 2, true, false)
	sample(9600, 2, true, false)
	for ms := 9900; ms <= 11900; ms += 250 {
		sample(ms, 2, false, false)
	}
	sample(12150, 2, true, false)
	sample(12400, 2, true, true)
}

func BenchmarkEmptyFrame(b *testing.B) {
	f := frame{1170, 820, make([]byte, 1170*820*4)}
	for i := range f.pixels {
		f.pixels[i] = 35
	}
	b.ResetTimer()
	for range b.N {
		f.detect()
	}
}
