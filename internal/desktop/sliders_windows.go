package desktop

import (
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/ui"
	"strings"
)

type sliderDrag struct {
	key     string
	rect    image.Rectangle
	preview core.Settings
}

// Mouse moves only affect the view. Save once at release, never on a lost capture.
func (a *app) beginDrag(x int) {
	key, ok := strings.CutPrefix(a.pressed, "slide:")
	if !ok {
		return
	}
	for _, hit := range a.hits {
		if hit.Action == a.pressed {
			a.drag = &sliderDrag{key, hit.Rect, a.Config.Clone()}
			user("SetCapture", a.h)
			a.moveDrag(x)
			return
		}
	}
}
func (a *app) moveDrag(x int) {
	d := a.drag
	if d == nil {
		return
	}
	next := a.Config.Clone()
	f, ok := a.Number(&next, d.key)
	if !ok {
		a.endDrag(false)
		return
	}
	n := f.Slide(d.rect, x)
	if a.Selected == core.Walk && f.Key == "duration" {
		n = ((n + 30) / 60) * 60
	}
	a.setNumber(&next, f, n)
	d.preview = next
	a.Hover = "slide:" + d.key
	a.invalidate()
}
func (a *app) endDrag(commit bool) {
	d := a.drag
	if d == nil {
		return
	}
	a.drag = nil
	a.pressed = ""
	if user("GetCapture") == a.h {
		user("ReleaseCapture")
	}
	if commit {
		a.Focus = "slide:" + d.key
		a.save(d.preview)
	}
	a.invalidate()
}
func (a *app) setNumber(s *core.Settings, f ui.Field, n int) {
	*f.Num = max(f.Low, min(f.High, n))
	if f.Key == "opacity" {
		s.AutoOpacity = false
	}
	if a.Page == "timers" && a.Selected == core.Blink {
		s.AdjustBlink(f.Key)
	}
}
func (a *app) changeNumber(key string, step int, absolute bool) {
	s := a.Config.Clone()
	if f, ok := a.Number(&s, key); ok {
		n := step
		if !absolute {
			n += *f.Num
		}
		a.setNumber(&s, f, n)
		a.save(s)
		a.invalidate()
	}
}
func (a *app) sliderKey(key uintptr) bool {
	if a.drag != nil {
		if key == 27 {
			a.endDrag(false)
		}
		return true
	}
	name, ok := strings.CutPrefix(a.Focus, "slide:")
	if !ok {
		return false
	}
	switch key {
	case 37, 40:
		a.changeNumber(name, -1, false)
	case 38, 39:
		a.changeNumber(name, 1, false)
	case 36:
		a.changeNumber(name, 0, true)
	case 35:
		a.changeNumber(name, 9999, true)
	default:
		return false
	}
	return true
}
func (a *app) resetTiming() {
	s := a.Config.Clone()
	k := a.Selected
	if k < 0 || k >= s.N() {
		return
	}
	t := s.At(k)
	if k <= core.Walk {
		orig := core.Defaults().Timers[k]
		t.Minutes, t.EverySec, t.Seconds = orig.Minutes, orig.EverySec, orig.Seconds
		if k == core.Blink {
			s.SetIntensity(1)
			s.NoticeBlink = 0
		}
	} else {
		t.Minutes, t.Seconds = 60, 30
	}
	a.save(s)
}
