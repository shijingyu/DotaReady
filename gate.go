package main

import "time"

// Require two recent hits on the same foreground window. Losing focus or
// failing capture does not count as proof that an accepted dialog is gone.
type gate struct {
	window                      uintptr
	lastHit, missingSince, sent time.Time
}

func (g *gate) interrupt() {
	g.window = 0
	g.lastHit = time.Time{}
	g.missingSince = time.Time{}
}

func (g *gate) observe(now time.Time, window uintptr, hit bool) bool {
	if !hit {
		g.lastHit = time.Time{}
		if window != g.window || g.missingSince.IsZero() {
			g.missingSince = now
		}
		if now.Sub(g.missingSince) >= 2*time.Second && now.Sub(g.sent) >= 6*time.Second {
			g.sent = time.Time{}
		}
		g.window = window
		return false
	}
	g.missingSince = time.Time{}
	ok := g.window == window && !g.lastHit.IsZero() && now.Sub(g.lastHit) < time.Second && g.sent.IsZero()
	g.lastHit = now
	g.window = window
	return ok
}
