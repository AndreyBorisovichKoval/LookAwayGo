//go:build windows

package desktop

import (
	"testing"
	"unsafe"

	"lookawaygo/internal/core"
	"lookawaygo/internal/ui"
)

// Called on the locked Win32 thread of TestNativeHiddenWindows.
func testWeekPicker(t *testing.T, a *app) {
	t.Helper()
	before := a.Config.Clone()
	defer func() { a.editLoop = nil; a.pickLoop = nil; a.WorkDay = 0; a.save(before) }()
	a.action("section:3")
	click := func(d *pickerWindow, key string) {
		t.Helper()
		for _, hit := range d.hits {
			if hit.Action != key {
				continue
			}
			center := hit.Rect.Min.Add(hit.Rect.Max).Div(2)
			pos := uintptr(center.X) | uintptr(center.Y)<<16
			user("SendMessageW", d.h, 0x201, 0, pos)
			user("SendMessageW", d.h, 0x202, 0, pos)
			return
		}
		t.Fatalf("missing %q in %v", key, d.Picker)
	}
	a.pickLoop = func(d *pickerWindow) {
		if d.Mode != ui.PickShift || d.Side != 0 || user("IsWindowVisible", d.h) != 0 {
			t.Fatal("invalid shift window")
		}
		click(d, "hour:-1")
		pt := point{int32(d.buffer.w * 3 / 4), int32(d.buffer.h / 2)}
		user("ClientToScreen", d.h, uintptr(unsafe.Pointer(&pt)))
		pos := uintptr(uint16(pt.X)) | uintptr(uint16(pt.Y))<<16
		for range 2 {
			user("SendMessageW", d.h, 0x20a, 60<<16, pos)
		}
		if d.Value[0] != 535 {
			t.Fatalf("expected 08:55 after wheel, got %v", d.Picker)
		}
		click(d, "step:1")
		click(d, "minute:2")
		click(d, "side:1")
		click(d, "hour:-1")
		if d.Value != [2]int{537, 1020} {
			t.Fatal(d.Value)
		}
		click(d, "apply")
	}
	a.action("opt:from")
	if a.Config.From != 537 || a.Config.To != 1020 || a.Config.Hours {
		t.Fatal("editing enables filter or failed to apply")
	}
	a.action("opt:hours")
	a.action("day:3")
	a.pickLoop = func(d *pickerWindow) {
		if d.Side != 1 {
			t.Fatal("wrong side")
		}
		click(d, "hour:-2")
		user("SendMessageW", d.h, 0x100, 27, 0)
		if !d.done || d.accepted {
			t.Fatal("escape")
		}
	}
	a.action("opt:to")
	if len(a.Config.Week) != 0 || !a.Config.Hours || a.WorkDay != 3 {
		t.Fatal("canceled settings")
	}
	a.editLoop = func(e *entryDialog) {
		if user("GetWindow", e.h, 4) != a.picker.h {
			t.Fatal("wrong edit dialog owner")
		}
		user("SendMessageW", e.entry, 0xb1, 0, ^uintptr(0))
		for _, r := range "08:37" {
			user("SendMessageW", e.entry, 0x102, uintptr(r), 1)
		}
		user("SendMessageW", e.h, 0x111, 1, 0)
	}
	a.pickLoop = func(d *pickerWindow) {
		user("SendMessageW", d.h, 0x100, 113, 0)
		if d.Value[0] != 517 || !d.Fine {
			t.Fatal("manual", d.Value)
		}
		click(d, "apply")
	}
	a.action("opt:from")
	a.editLoop = nil
	if a.Config.ShiftFor(3).From != 517 || a.Config.From != 537 {
		t.Fatal("independent hours")
	}
	a.pickLoop = func(d *pickerWindow) {
		if d.Mode != ui.PickLunch {
			t.Fatal(d.Mode)
		}
		click(d, "hour:-1")
		click(d, "side:1")
		click(d, "hour:-1")
		click(d, "apply")
	}
	a.action("opt:lunch")
	a.pickLoop = func(d *pickerWindow) {
		click(d, "apply")
		if d.Error == "" || d.done {
			t.Fatal("empty copy")
		}
		click(d, "mask:96")
		click(d, "apply")
	}
	a.action("opt:copyshift")
	w := a.Config.ShiftFor(7)
	if w.From != 517 || w.LunchFrom != 720 || w.LunchTo != 780 || !w.Lunch || a.Config.Days != 31 {
		t.Fatal(w)
	}
	a.pickLoop = func(d *pickerWindow) { click(d, "mark:6"); click(d, "apply") }
	a.action("opt:days")
	a.pickLoop = func(d *pickerWindow) {
		user("SendMessageW", d.h, 0x100, 37, 0)
		user("SendMessageW", d.h, 0x100, 40, 0)
		user("SendMessageW", d.h, 0x100, 13, 0)
	}
	a.action("opt:limit")
	var read core.Settings
	if err := core.Read(a.configPath, &read); err != nil || read.Days != 63 || read.Limit != 60 || read.ShiftFor(6) != w || a.modal != 0 || a.picker != nil {
		t.Fatal("week persistence", read.Options, err)
	}
	a.pickLoop = func(d *pickerWindow) { click(d, "template:3") }
	a.render()
	found := false
	for _, h := range a.hits {
		if h.Action == "opt:template" {
			center := h.Rect.Min.Add(h.Rect.Max).Div(2)
			pos := uintptr(center.X) | uintptr(center.Y)<<16
			user("SendMessageW", a.h, 0x201, 0, pos)
			user("SendMessageW", a.h, 0x202, 0, pos)
			found = true
			break
		}
	}
	night := a.Config.ShiftFor(3)
	if !found || night.From != 1320 || night.To != 360 || !night.Lunch || !night.LunchFits() || a.Config.ShiftFor(6) != w {
		t.Fatal("night preset", night)
	}
	a.pickLoop = func(d *pickerWindow) { d.key(38); d.key(13) }
	a.action("opt:template")
	if a.Config.ShiftFor(3).From != 600 {
		t.Fatal("arrow selection")
	}
	a.pickLoop = func(d *pickerWindow) { click(d, "template:6") }
	a.action("opt:template")
	if _, custom := a.Config.Week[3]; custom || a.Config.ShiftFor(3) != a.Config.Shift {
		t.Fatal("revert to shared")
	}
	a.pickLoop = func(d *pickerWindow) {
		if d.Mode == ui.PickTemplate {
			click(d, "template:5")
			return
		}
		click(d, "hour:2")
		click(d, "cancel")
	}
	a.action("opt:template")
	if _, custom := a.Config.Week[3]; custom {
		t.Fatal("canceled custom shift")
	}
	t.Log("Verified preset list, inheritance, clock, wheel, manual entry, Esc, day selection, copy, lunch and daily limit")
}
