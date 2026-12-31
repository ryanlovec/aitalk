package main

import (
	"math"
	"time"
)

// The viewport changes once per transition. Only the visible, hit-tested
// outline moves each frame, so the web view never reflows text mid-flight.
type islandBounds struct{ width, height, radius float64 }
type islandMotion struct {
	from, to islandBounds
	started  time.Time
	duration time.Duration
}

func (m *islandMotion) frame(now time.Time) (islandBounds, bool) {
	if m.duration <= 0 || now.Sub(m.started) >= m.duration {
		return m.to, false
	}
	t := max(0., float64(now.Sub(m.started))/float64(m.duration))
	// A short acceleration into a long soft landing, with no overshoot.
	s := 1 - math.Pow(1-t, 4)*(1+4*t)
	lerp := func(a, b float64) float64 { return a + (b-a)*s }
	return islandBounds{lerp(m.from.width, m.to.width), lerp(m.from.height, m.to.height), lerp(m.from.radius, m.to.radius)}, true
}
func (m *islandMotion) move(to islandBounds, now time.Time, instant bool) {
	here, _ := m.frame(now)
	*m = islandMotion{from: here, to: to, started: now}
	if instant || here == to || here.width == 0 {
		return
	}
	switch {
	case to.height < here.height:
		m.duration = 240 * time.Millisecond
	case to.height-here.height < 120:
		m.duration = 230 * time.Millisecond
	default:
		m.duration = 340 * time.Millisecond
	}
}
func (m islandMotion) viewport(moving bool) islandBounds {
	if !moving {
		return m.to
	}
	return islandBounds{max(m.from.width, m.to.width), max(m.from.height, m.to.height), m.to.radius}
}
