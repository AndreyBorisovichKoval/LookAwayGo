package ui

import (
	"image"
	"testing"

	"lookawaygo/internal/core"
)

func TestClockSelection(t *testing.T) {
	s := core.Defaults()
	p := Picker{Mode: PickShift, Value: [2]int{0, 1439}}
	p.Select("hour:-1")
	p.Select("minute:-1")
	if p.Value[0] != 1435 {
		t.Fatal(p)
	}
	p.Select("hour:1")
	p.Select("minute:2")
	p.Select("side:1")
	p.Select("step:1")
	p.Spin(1, 1)
	if p.Value != [2]int{5, 1380} || p.Column != 1 || p.Step() != 1 {
		t.Fatal(p)
	}
	for i, span := range Shifts {
		if ShiftIndex(core.Shift{From: span[0], To: span[1]}) != i {
			t.Fatal(i)
		}
	}
	if ShiftIndex(core.Shift{From: 2, To: 20}) != len(Shifts) || len(ShiftNames(s)) != len(Shifts)+1 {
		t.Fatal("custom shift")
	}
	p = Picker{Mode: PickDuration, Minimum: 1, Maximum: 240, Value: [2]int{239}}
	p.Select("hour:1")
	if p.Value[0] != 240 {
		t.Fatal(p)
	}
	p.Select("hour:1")
	if p.Value[0] != 1 {
		t.Fatal(p)
	}
	p.Value[0] = 0
	if p.Validate(s) == "" {
		t.Fatal("zero snooze")
	}
	p.Minimum = 0
	if p.Validate(s) != "" {
		t.Fatal("zero daily limit")
	}
	p = Picker{Mode: PickLunch, Shift: core.Shift{From: 1320, To: 300}, Value: [2]int{1380, 60}}
	if p.Validate(s) != "" {
		t.Fatal("overnight lunch")
	}
	p.Value[1] = 301
	if p.Validate(s) == "" {
		t.Fatal("lunch past end")
	}
}
func TestCopyCheckboxes(t *testing.T) {
	p := Picker{Mode: PickCopy, Source: 3}
	if p.Validate(core.Defaults()) == "" {
		t.Fatal("empty selection")
	}
	p.Select("mask:31")
	p.Select("mark:3")
	p.Select("mark:6")
	if p.Mask != 31-4+32 {
		t.Fatal(p)
	}
	p.Select("mask:96")
	if p.Mask != 96 {
		t.Fatal(p)
	}
	p.Select("mask:127")
	if p.Mask != 123 {
		t.Fatal(p)
	}
}
func TestWeekControlsAtScale(t *testing.T) {
	fonts := NewType()
	check := func(img *image.RGBA, hits []Hit, keys ...string) {
		t.Helper()
		seen := map[string]bool{}
		for _, h := range hits {
			mid := h.Rect.Min.Add(h.Rect.Max).Div(2)
			if h.Rect.Empty() || !h.Rect.In(img.Bounds()) || HitTest(hits, mid) != h.Action {
				t.Fatalf("unreachable %v in %v", h, img.Bounds())
			}
			seen[h.Action] = true
		}
		for _, k := range keys {
			if !seen[k] {
				t.Fatal("missing " + k)
			}
		}
	}
	for _, dpi := range []int{96, 120, 192} {
		for lang := 0; lang < 3; lang++ {
			s := core.Defaults()
			s.EN, s.Tajik = lang == 1, lang == 2
			s.Hours, s.Lunch = true, true
			p := Panel{Page: "settings", Section: HoursSection, WorkDay: 4, Dark: lang == 1, Contrast: lang == 2, Config: s, Portrait: dpi == 120}
			w, h := Dimensions(p.Portrait)
			img, hits := PanelImage(fonts, p, w*dpi/96, h*dpi/96)
			check(img, hits, "opt:template", "day:0", "day:7", "opt:days", "opt:workday", "opt:from", "opt:to", "opt:lunch", "opt:lunchfrom", "opt:lunchto", "opt:copyshift", "opt:limit", "busy", "mastertoday")
			img, hits = PickerImage(fonts, s, p.Dark, p.Contrast, Picker{Mode: PickTemplate, Source: 4}, PickerWidth*dpi/96, PickerHeight*dpi/96)
			check(img, hits, "close", "cancel", "template:0", "template:1", "template:2", "template:3", "template:4", "template:5", "template:6")
			for _, mode := range []int{PickShift, PickCopy, PickTime, PickDuration, PickDays, PickLunch} {
				q := Picker{Mode: mode, Maximum: 1440, Value: [2]int{540, 1080}}
				img, hits = PickerImage(fonts, s, p.Dark, p.Contrast, q, PickerWidth*dpi/96, PickerHeight*dpi/96)
				keys := []string{"cancel", "close", "apply"}
				if q.Days() {
					keys = append(keys, "mask:31", "mask:96", "mask:127", "mark:1", "mark:7")
				} else {
					keys = append(keys, "hour:-2", "hour:2", "minute:1", "step:1", "step:5", "manual")
					if q.Pair() {
						keys = append(keys, "side:0", "side:1")
					}
				}
				check(img, hits, keys...)
			}
		}
	}
}
