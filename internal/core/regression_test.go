package core

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestLegacySettingsAndSoftLevel(t *testing.T) {
	s := Defaults()
	err := json.Unmarshal([]byte(`{"version":1,"style":"auto","timers":[{"interval_minutes":7,"duration_seconds":12},{"interval_minutes":19,"duration_seconds":15},{"interval_minutes":35,"duration_seconds":120}]}`), &s)
	if err != nil || s.Validate() != nil || s.Timers[Walk].Level != 2 || s.Scale != 100 {
		t.Fatal(s, err)
	}
	s.Timers[Walk].Level = 0
	s.Timers[Far].Disabled = true
	s.Timers[Blink].Until = "2027-01-01"
	b, _ := json.Marshal(s)
	next := Defaults()
	if err = json.Unmarshal(b, &next); err != nil || !reflect.DeepEqual(s, next) {
		t.Fatal(next)
	}
}
func TestOvernightSchedule(t *testing.T) {
	s := Defaults()
	s.Hours = true
	s.From = 22 * 60
	s.To = 6 * 60
	s.Days = 1
	monday := time.Date(2026, 12, 21, 23, 0, 0, 0, time.Local)
	for _, test := range []struct {
		offset time.Duration
		yes    bool
	}{{-2 * time.Hour, false}, {0, true}, {5 * time.Hour, true}, {7 * time.Hour, false}, {24 * time.Hour, false}} {
		if s.InHours(monday.Add(test.offset)) != test.yes {
			t.Fatal(test)
		}
	}
	l := LimitState{}
	s.Limit = 20
	l.Due(monday, s)
	l.Seconds = 1200
	if !l.Due(monday, s) || l.Due(monday.Add(2*time.Hour), s) {
		t.Fatal("daily reset")
	}
}
func TestFreezeAndRead(t *testing.T) {
	s := Defaults()
	s.Timers[0].Counting = 1
	now := time.Now()
	var p Schedule
	p.Reset(now, s)
	p.Advance(now.Add(4*time.Minute), s, 4*time.Minute, Freeze)
	if p.Due[Walk].Sub(now) != 34*time.Minute {
		t.Fatal("freeze")
	}
	s.ReadMode = true
	k, _, ok := p.Advance(now.Add(9*time.Minute), s, 9*time.Minute, Allow)
	if !ok || k != Blink {
		t.Fatal(k)
	}
}
func TestNoPrivateSettingsOnExport(t *testing.T) {
	s := Defaults()
	s.Name = "Test"
	s.Animation = "local"
	s.Melody = 4
	s.CustomSound = "local"
	s.Timers[0].Until = "2030-01-01"
	shared := s.Shared()
	if shared.Animation != "" || shared.Name != "" || shared.CustomSound != "" || shared.Timers[0].Until != "" || shared.Melody != 0 {
		t.Fatal(shared)
	}
}
