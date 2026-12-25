//go:build windows

package desktop

import (
	stdbytes "bytes"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/ui"
)

func TestNativeHiddenWindows(t *testing.T) {
	if os.Getenv("LOOKAWAY_NATIVE_TEST") != "1" {
		t.Skip("Run test.ps1 -Native in an interactive session")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if unsafe.Sizeof(notifyData{}) != 976 || unsafe.Sizeof(windowClass{}) != 80 || unsafe.Sizeof(bitmapInfo{}) != 40 {
		t.Fatal("incorrect x64 ABI")
	}
	if err := initClass(); err != nil {
		t.Fatal(err)
	}
	defer user("UnregisterClassW", uintptr(unsafe.Pointer(className)), instance)
	a := &app{fonts: ui.NewType(), configPath: filepath.Join(t.TempDir(), "settings.json")}
	host = a
	defer func() { host = nil }()
	a.Config = core.Defaults()
	a.Dark = systemDark()
	a.plan.Reset(time.Now(), a.Config)
	a.h = newWindow(0, settingsStyle, image.Rect(0, 0, 400, 300))
	if a.h == 0 {
		t.Fatal("CreateWindowEx")
	}
	defer user("DestroyWindow", a.h)
	a.arrange(true)
	a.render()
	if len(a.hits) < 30 || a.surface == nil {
		t.Fatal("no panel")
	}
	defer a.surface.close()
	for _, k := range []string{"pick:lynx", "auto", "edit", "pick:owl", "edit", "detail:2"} {
		a.action(k)
	}
	for _, step := range []struct{ key, text string }{{"opt:interval", "31"}, {"opt:duration", "299"}} {
		a.editLoop = func(d *entryDialog) {
			if user("IsWindowVisible", d.h) != 0 {
				t.Fatal("dialog should be hidden")
			}
			user("SendMessageW", d.entry, 0xb1, 0, ^uintptr(0))
			for _, c := range step.text {
				user("SendMessageW", d.entry, 0x102, uintptr(c), 1)
			}
			user("SendMessageW", d.h, 0x111, 1, 0)
		}
		a.action(step.key)
	}
	a.editLoop = nil
	a.action("timers")
	a.action("today:2")
	if a.Config.Enabled(2, time.Now()) || !a.Config.Enabled(0, time.Now()) || !a.Config.Enabled(1, time.Now()) {
		t.Fatal("day switch")
	}
	a.action("today:2")
	a.action("toggle:1")
	if !a.Config.Timers[1].Disabled {
		t.Fatal("checkbox")
	}
	a.action("toggle:1")
	var cfg core.Settings
	if err := core.Read(a.configPath, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Style != eyes.Auto || len(cfg.Pool()) != 13 || cfg.Timers[2].Minutes != 31 || cfg.Timers[2].Seconds != 299 {
		t.Fatal(cfg)
	}
	a.action("detail:0")
	a.render()
	var track image.Rectangle
	for _, hit := range a.hits {
		if hit.Action == "slide:interval" {
			track = hit.Rect
		}
	}
	if track.Empty() {
		t.Fatal("missing slider")
	}
	send := func(msg uintptr, x int) {
		y := (track.Min.Y + track.Max.Y) / 2
		user("SendMessageW", a.h, msg, 0, uintptr(y<<16|x))
	}
	send(0x201, track.Min.X+8)
	send(0x200, track.Max.X+5)
	if a.drag == nil || a.drag.preview.At(core.Blink).EverySec != 120 || a.Config.At(core.Blink).EverySec != 30 {
		t.Fatal("live preview")
	}
	send(0x202, track.Max.X+5)
	if a.Config.At(core.Blink).EverySec != 120 || a.drag != nil {
		t.Fatal("commit failed")
	}
	a.key(37)
	if a.Config.At(core.Blink).EverySec != 119 {
		t.Fatal("key failed")
	}
	send(0x201, track.Min.X)
	a.key(27)
	if a.Config.At(core.Blink).EverySec != 119 || a.drag != nil {
		t.Fatal("revert failed")
	}
	a.action("quick:15")
	a.action("inc:interval")
	if err := core.Read(a.configPath, &cfg); err != nil || cfg.At(core.Blink).EverySec != 16 {
		t.Fatal(cfg, err)
	}
	a.action("settings")
	testSessionEvents(t, a)
	testChangedTimers(t, a)
	testResponses(t, a)
	t.Log("Verified lock and power events, snooze deadlines, rescheduling, daily limits and saved statistics")
	testWeekPicker(t, a)
	testVisibility(t, a)
	a.action("section:10")
	a.action("visual:2")
	a.action("quality:3")
	if err := core.Read(a.configPath, &cfg); err != nil || cfg.Graphics != eyes.Minimal || cfg.Quality != eyes.Ultra {
		t.Fatal("graphics not saved", err)
	}
	a.action("visual:0")
	a.action("quality:0")
	a.action("section:9")
	a.action("viewmode:1")
	a.action("viewmode:5")
	a.action("opt:loop")
	if a.Config.FarView != core.SceneOnly || a.Config.WalkView != core.TextOnly || !a.Config.LoopScenes {
		t.Fatal("independent scene modes")
	}
	a.action("viewmode:0")
	a.action("viewmode:3")
	a.action("opt:loop")
	a.action("detail:0")
	a.action("resettime")
	if a.Config.Intensity() != 1 {
		t.Fatal("reset")
	}
	t.Logf("Displays %v, dark %t, panel %d x %d", screens(), a.Dark, a.surface.w, a.surface.h)
	t.Logf("Windows UI locale %s", windowsLanguage())
	testDisplayTargets(t, a)
	for _, k := range []core.Kind{core.Blink, core.Far, core.Walk} {
		r := &reminder{k: k, id: "lagoon", count: 3, level: a.Config.At(k).Level, duration: 6 * time.Second}
		a.running = r
		a.createOverlays()
		if len(r.views) != len(screens()) {
			t.Fatal("overlay count")
		}
		r.started = time.Now()
		target := user("FindWindowW", uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf("LookAwayGo"))))
		if target != a.h {
			t.Fatalf("second launch found %v instead of the panel %v", target, a.h)
		}
		if !a.frame(r.started.Add(time.Second)) {
			t.Fatal("UpdateLayeredWindow")
		}
		for _, v := range r.views {
			if user("IsWindowVisible", v.hwnd) != 0 {
				t.Fatal("test window must be hidden")
			}
			if k == core.Blink && (v.bar == 0 || len(v.barHits) < 2) {
				t.Fatal("blink snooze missing")
			}
			if k != core.Blink && v.shade == 0 {
				t.Fatal("no dimmer")
			}
			if k != core.Blink && (v.button.Empty() || !v.button.In(image.Rect(0, 0, v.buffer.w, v.buffer.h))) {
				t.Fatal(v.button)
			}
		}
		if k == core.Far || k == core.Walk {
			original := append([]byte(nil), r.views[0].buffer.pix...)
			start := time.Now()
			for range 6 {
				r.advanceMotion(50 * time.Millisecond)
				if !a.frame(time.Now()) {
					t.Fatal("scene frame")
				}
			}
			if stdbytes.Equal(original, r.views[0].buffer.pix) {
				t.Fatal("animation lost between timer ticks")
			}
			t.Logf("scene %d on %d screens: %v mean", k, len(r.views), time.Since(start)/6)
			for _, v := range r.views {
				if v.area.Size() != image.Pt(v.buffer.w, v.buffer.h) || v.hits[0].Action != "later" {
					t.Fatal(v.area)
				}
			}
		}
		if k == core.Blink {
			for _, id := range []string{"aurora", "atlas", "lagoon", "cosmos"} {
				r.id = id
				a.frame(time.Now())
				started := time.Now()
				for i := 0; i < 8; i++ {
					r.elapsed = time.Millisecond * time.Duration(670+i*30)
					if !a.frame(time.Now()) {
						t.Fatal(id)
					}
				}
				t.Logf("%s · %v · mean per frame for all hidden windows %s", id, r.views[0].area.Size(), time.Since(started)/8)
			}
		}
		r.close()
		a.running = nil
	}
}
