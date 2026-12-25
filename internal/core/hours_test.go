package core

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"testing"
	"time"
)

func TestWeekCompatibilityAndCopies(t *testing.T) {
	s := Defaults()
	if s.Hours || s.Lunch {
		t.Fatal("new settings must not restrict reminders")
	}
	if err := json.Unmarshal([]byte(`{"version":2,"hours_enabled":true,"weekday_mask":5,"from_minute":480,"to_minute":997}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Validate() != nil || s.ShiftFor(3).From != 480 || s.ShiftFor(1).To != 997 || s.Lunch || s.Days != 5 || !s.Hours {
		t.Fatal(s.Options)
	}
	w := Shift{From: 1320, To: 360, Lunch: true, LunchFrom: 60, LunchTo: 105}
	s.SetShift(3, w)
	s.CopyShift(3, 127)
	if s.Days != 5 || len(s.Week) != 7 || s.ShiftFor(6) != w || s.ShiftFor(0).From != 480 {
		t.Fatal("copy changed workdays or shared schedule", s.Options)
	}
	delete(s.Week, 1)
	s.CopyShift(0, 2)
	s.From = 500
	if s.ShiftFor(1).From != 500 || s.ShiftFor(2).From != 480 {
		t.Fatal("inheritance and independent copy")
	}
	for _, other := range []Settings{s.Clone(), s.ProfileCopy(), s.Shared()} {
		if other.ShiftFor(3) != w {
			t.Fatal("lost hours")
		}
		delete(other.Week, 3)
		if s.ShiftFor(3) != w {
			t.Fatal("aliasing")
		}
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := Save(path, s.Shared()); err != nil {
		t.Fatal(err)
	}
	restored := Defaults()
	if err := Read(path, &restored); err != nil || restored.Validate() != nil || !maps.Equal(s.Week, restored.Week) || s.Shift != restored.Shift || restored.Days != s.Days {
		t.Fatal("hours round trip", err, restored.Options)
	}
}
func TestWeeklyHoursAtMidnight(t *testing.T) {
	s := Defaults()
	s.Hours = true
	s.Days = 1 | 16 | 64
	s.SetShift(1, Shift{From: 1320, To: 360, Lunch: true, LunchFrom: 1410, LunchTo: 30})
	s.SetShift(5, Shift{From: 1320, To: 360, Lunch: true, LunchFrom: 75, LunchTo: 120})
	s.SetShift(7, Shift{From: 1380, To: 360})
	// 21 December 2026 is a Monday. All boundaries use local civil time.
	for _, c := range []struct {
		day, h, m     int
		active, lunch bool
	}{
		{21, 5, 59, true, false}, {21, 6, 0, false, false}, {21, 21, 59, false, false}, {21, 22, 0, true, false},
		{21, 23, 29, true, false}, {21, 23, 30, false, true}, {22, 0, 0, false, true}, {22, 0, 30, true, false},
		{22, 5, 59, true, false}, {22, 6, 0, false, false}, {22, 12, 0, false, false},
		{26, 1, 14, true, false}, {26, 1, 15, false, true}, {26, 2, 0, true, false}, {26, 6, 0, false, false},
	} {
		now := time.Date(2026, 12, c.day, c.h, c.m, 0, 0, time.Local)
		a, l := s.HoursAt(now)
		if a != c.active || l != c.lunch || a != s.InHours(now) {
			t.Errorf("%v active=%v lunch=%v", now, a, l)
		}
	}
	now := time.Date(2026, 12, 22, 0, 15, 0, 0, time.Local)
	s.Days |= 2
	s.SetShift(2, Shift{From: 660, To: 660})
	if !s.InHours(now) || !s.InHours(now.Add(23*time.Hour)) || s.InHours(now.Add(24*time.Hour)) {
		t.Fatal("full calendar day should override previous lunch")
	}
	s.Hours = false
	if a, l := s.HoursAt(now.Add(24 * time.Hour)); !a || l {
		t.Fatal("disabled schedule")
	}
}
func TestLunchBoundsAndValidation(t *testing.T) {
	s := Defaults()
	for day, w := range map[int]Shift{0: {From: -1}, 1: {To: 1440}, 2: {From: 480, To: 1020, Lunch: true, LunchFrom: 450, LunchTo: 600},
		3: {From: 1320, To: 360, Lunch: true, LunchFrom: 280, LunchTo: 420}, 4: {Lunch: true, LunchFrom: 300, LunchTo: 300},
		5: {From: 100, To: 140, Lunch: true, LunchFrom: 100, LunchTo: 140}, 8: {}, -1: {}} {
		bad := s.Clone()
		bad.SetShift(day, w)
		if bad.Validate() == nil {
			t.Errorf("bad day %d or shift accepted: %+v", day, w)
		}
	}
	for _, start := range []int{0, 540, 1410, 1439} {
		for duration := 1; duration <= 1440; duration++ {
			w := Shift{From: start, To: (start + duration) % 1440, LunchFrom: 780, LunchTo: 840}
			u := w.WithLunch()
			if u.Lunch != (duration > 1) || !u.valid() || w.LunchFits() && (w.LunchFrom != u.LunchFrom || w.LunchTo != u.LunchTo) {
				t.Fatalf("invalid suggestion %+v => %+v", w, u)
			}
		}
	}
}
