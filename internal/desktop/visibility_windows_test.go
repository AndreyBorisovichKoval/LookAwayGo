//go:build windows

package desktop

import (
	stdbytes "bytes"
	"image"
	"image/color"
	"testing"
	"time"
	"unsafe"

	"lookawaygo/internal/core"
	"lookawaygo/internal/ui"
)

func TestChangingBackground(t *testing.T) {
	var r opacityRamp
	r.update(0, 62, true)
	r.update(time.Second, 80, false)
	if r.at(time.Second) != 62 || r.at(1200*time.Millisecond) != 71 || r.at(1400*time.Millisecond) != 80 {
		t.Fatal(r)
	}
	r.update(1200*time.Millisecond, 70, false)
	if r.at(1200*time.Millisecond) != 71 || r.at(1600*time.Millisecond) != 70 {
		t.Fatal("interrupted ramp", r)
	}
	r.update(1700*time.Millisecond, 100, true)
	if r.at(1700*time.Millisecond) != 100 {
		t.Fatal("manual", r)
	}
}
func TestScaledToneMatchesPreview(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	src.SetRGBA(0, 0, color.RGBA{203, 240, 255, 255})
	src.SetRGBA(2, 1, color.RGBA{183, 141, 100, 190})
	src.SetRGBA(3, 1, color.RGBA{26, 35, 71, 80})
	before := stdbytes.Clone(src.Pix)
	for _, n := range []int{2, 4, 8} {
		newBuffer := func() dib { return dib{w: n, h: n / 2, pix: make([]byte, n*n*2)} }
		plain, toned := newBuffer(), newBuffer()
		tone := ui.EyeTone(core.Defaults(), true)
		plain.scale(src)
		toned.scaleWithTone(src, tone)
		for i := 0; i < len(toned.pix); i += 4 {
			a := plain.pix[i+3]
			for j := i; j < i+3; j++ {
				if toned.pix[j] != tone[a][plain.pix[j]] || toned.pix[i+3] != a {
					t.Fatal(n, i, j)
				}
			}
		}
		if !stdbytes.Equal(src.Pix, before) {
			t.Fatal("mutated source")
		}
	}
}

func testVisibility(t *testing.T, a *app) {
	t.Helper()
	before := a.Config.Clone()
	defer func() {
		a.pickLoop = nil
		if a.running != nil {
			a.running.close()
			a.running = nil
		}
		a.save(before)
	}()
	a.action("section:1")
	a.action("opt:visibility")
	if a.Section != ui.VisibilitySection {
		t.Fatal("animation shortcut")
	}
	a.action("eyemode:2")
	a.action("inc:opacity")
	if a.Config.AutoOpacity || a.Config.Alpha != 71 || a.Config.EyeMode != core.Prominent {
		t.Fatal(a.Config.Options)
	}
	a.action("opt:autoopacity")
	a.action("opt:nighteyes")
	a.pickLoop = func(d *pickerWindow) { d.act("hour:-1"); d.act("side:1"); d.act("minute:2"); d.act("apply") }
	a.action("opt:nighthours")
	a.pickLoop = nil
	var read core.Settings
	if err := core.Read(a.configPath, &read); err != nil || !read.AutoOpacity || read.Alpha != 71 || read.NightEyes || read.NightFrom != 1260 || read.NightTo != 430 || read.EyeMode != core.Prominent || read.Timers != before.Timers {
		t.Fatal("saved visibility", read.Options, err)
	}
	a.action("eyemode:0")
	a.render()
	for _, hit := range a.hits {
		if hit.Action == "slide:opacity" {
			p := hit.Rect
			pos := uintptr(p.Min.X+1) | uintptr((p.Min.Y+p.Max.Y)/2)<<16
			user("SendMessageW", a.h, 0x201, 0, pos)
			if a.drag == nil || a.drag.preview.AutoOpacity || !a.Config.AutoOpacity {
				t.Fatal("drag")
			}
			a.key(27)
			if !a.Config.AutoOpacity {
				t.Fatal("drag revert")
			}
			user("SendMessageW", a.h, 0x201, 0, pos)
			user("SendMessageW", a.h, 0x202, 0, pos)
			break
		}
	}
	if a.Config.AutoOpacity || a.Config.Alpha != 25 {
		t.Fatal("manual override from slider")
	}
	a.Config = before.Clone()
	a.Config.Timers[0].Level = 1
	r := &reminder{k: core.Blink, id: "lagoon", level: 1, count: 2, duration: 3 * time.Second, started: time.Now()}
	r.nextSample = r.started.Add(time.Second)
	a.running = r
	a.createOverlays()
	if len(r.views) == 0 || !a.frame(r.started) {
		t.Fatal("missing layers")
	}
	for _, v := range r.views {
		if v.shade == 0 || v.bar == 0 || v.shadeAlpha != 0 {
			t.Fatal("first frame")
		}
		v.stack(false)
		// Query top-level z order without showing any windows.
		for _, pair := range [][2]uintptr{{v.bar, v.hwnd}, {v.hwnd, v.shade}} {
			h := pair[1]
			for i := 0; i < 512 && h != 0 && h != pair[0]; i++ {
				h = user("GetWindow", h, 3)
			}
			if h != pair[0] {
				t.Fatal("incorrect layer order", pair)
			}
		}
	}
	for _, ms := range []int{200, 400, 1000, 2750, 2999} {
		r.elapsed = time.Duration(ms) * time.Millisecond
		if !a.frame(r.started.Add(r.elapsed)) {
			t.Fatal(ms)
		}
		for _, v := range r.views {
			var alpha byte
			if user("GetLayeredWindowAttributes", v.shade, 0, uintptr(unsafe.Pointer(&alpha)), 0) == 0 || alpha != byte(float64(v.dim)*a.Config.EyeFade(r.elapsed, r.duration)+.5) {
				t.Fatal("shade", ms, alpha)
			}
			if user("IsWindowVisible", v.hwnd) != 0 || user("IsWindowVisible", v.shade) != 0 || user("IsWindowVisible", v.bar) != 0 || len(v.barHits) < 2 {
				t.Fatal("visible test surface or missing snooze")
			}
		}
	}
	t.Log("Verified visibility controls, slider, night picker, hidden layer order and synchronized shading")
}
