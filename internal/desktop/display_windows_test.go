package desktop

import (
	"lookawaygo/internal/core"
	"lookawaygo/internal/ui"
	"testing"
	"time"
	"unsafe"
)

func testDisplayTargets(t *testing.T, a *app) {
	t.Helper()
	a.identifyDisplays(false)
	if len(a.displayLabels) != len(screens()) {
		t.Fatal("number of identify labels")
	}
	for _, h := range a.displayLabels {
		if user("IsWindowVisible", h) != 0 {
			t.Error("test should stay hidden")
		}
	}
	user("SendMessageW", a.h, 0x113, 3, 0)
	if len(a.displayLabels) != 0 {
		t.Fatal("identify labels did not close")
	}
	before := a.Config
	defer func() { a.Config = before; a.running = nil }()
	for i, sc := range screens() {
		a.Config.Monitor = i + 3
		a.Config.DisplayNumber = sc.Number
		for _, k := range []core.Kind{core.Blink, core.Far, core.Walk} {
			r := &reminder{k: k, id: "lagoon", count: 2, level: 2, duration: 6 * time.Second, started: time.Now()}
			a.running = r
			a.createOverlays()
			if len(r.views) != 1 || !r.views[0].area.In(sc.Bounds) || r.views[0].shade == 0 || !a.frame(r.started.Add(time.Second)) {
				r.close()
				t.Fatalf("display %d, kind %d", sc.Number, k)
			}
			v := r.views[0]
			var bounds rect
			if user("GetWindowRect", v.shade, uintptr(unsafe.Pointer(&bounds))) == 0 || bounds.image() != sc.Bounds {
				t.Error("incorrect dimmer target")
			}
			if user("IsWindowVisible", v.hwnd) != 0 || k == core.Blink && (!v.barRect.In(sc.Bounds) || v.bar == 0) {
				t.Error("overlay visibility or snooze bar")
			}
			r.close()
		}
	}
	// The original choice must survive a disconnected device.
	all := screens()
	missing := 65535
	for _, sc := range all {
		if sc.Number == missing {
			t.Skip("reserved test number is in use")
		}
	}
	a.Config.Monitor, a.Config.DisplayNumber = 3, missing
	for _, r := range []*reminder{{k: core.Far, warning: true}, {k: core.Walk, daily: true}} {
		a.running = r
		a.createOverlays()
		if len(r.views) != 1 || !r.views[0].area.In(all[ui.PrimaryIndex(all)].Bounds) || a.Config.DisplayNumber != missing {
			t.Error("primary fallback")
		}
		r.close()
	}
}
