package core

import (
	"slices"
	"testing"
	"time"
)

func TestDaySwitch(t *testing.T) {
	now := time.Date(2026, 12, 23, 23, 30, 0, 0, time.Local)
	s := Defaults()
	s.Timers[Walk].Until = Tomorrow(now)
	s.Timers[Far].Disabled = true
	var p Schedule
	p.Reset(now, s)
	if k, _, ok := p.Advance(now.Add(29*time.Minute), s, 0, Allow); !ok || k != Blink {
		t.Fatal(k)
	}
	p.Advance(now.Add(30*time.Minute), s, 0, Allow)
	if !s.Enabled(Walk, now.Add(time.Hour)) || p.Due[Walk] != now.Add(time.Hour) || s.Enabled(Far, now.Add(time.Hour)) {
		t.Fatal(p)
	}
	s.Off = true
	if _, _, ok := p.Advance(now.Add(time.Hour), s, 0, Allow); ok {
		t.Fatal("global off")
	}
}
func TestNotifications(t *testing.T) {
	now := time.Now()
	s := Defaults()
	s.Timers[Far].Minutes = 28
	s.Timers[Blink].Disabled = true
	var p Schedule
	p.Reset(now, s)
	k, w, ok := p.Advance(now.Add(28*time.Minute), s, 0, Allow)
	if ok {
		t.Fatal("unmerged", k, w)
	}
	k, w, ok = p.Advance(now.Add(30*time.Minute-25*time.Second), s, 0, Allow)
	if k != Walk || !ok || !w {
		t.Fatal("missing warning")
	}
	if _, _, ok := p.Advance(now.Add(31*time.Minute), s, 0, Hold); ok {
		t.Fatal("ignoring hold")
	}
	if k, w, ok := p.Advance(now.Add(32*time.Minute), s, 0, Allow); k != Walk || w || !ok {
		t.Fatal("late")
	}
}
func TestExtraActivityAndProfiles(t *testing.T) {
	s := Defaults()
	s.Extra = []Extra{{Name: "Water", Timer: Timer{Minutes: 1, Seconds: 5}}}
	s.Timers[Walk].Counting = 2
	p := Schedule{}
	now := time.Now()
	p.Reset(now, s)
	if k, w, ok := p.Advance(now.Add(time.Minute), s, 0, Allow); !ok || w || k != 3 {
		t.Fatal(k)
	}
	p.Advance(now.Add(6*time.Minute), s, 6*time.Minute, Allow)
	p.Advance(now.Add(7*time.Minute), s, 0, Allow)
	if p.Due[Walk] != now.Add(37*time.Minute) {
		t.Fatal(p)
	}
	c := s.Preset(2)
	c.Extra[0].Name = "Other"
	if s.Extra[0].Name != "Water" {
		t.Fatal("shared state")
	}
	s.Rules = []Rule{{App: "teams.exe", Policy: Freeze}}
	if s.Policy("Teams.EXE", true, true) != Freeze {
		t.Fatal("app priority")
	}
}
func TestStatsAndText(t *testing.T) {
	h := Stats{}
	now := time.Now()
	h.Record(now, Far, "done", 20, 0)
	h.Record(now.AddDate(0, 0, -1), Walk, "later", 0, 0)
	if h.Summary(now, 1).Deferred != 0 || h.Summary(now, 7).Deferred != 1 || h.Summary(now, 7).Rest != 20 {
		t.Fatal(h)
	}
	s := Defaults()
	var b Bag
	var seen []string
	for range s.Prompts(Far) {
		msg, n := s.Prompt(Far, b)
		b = n
		if slices.Contains(seen, msg) {
			t.Fatal("duplicate")
		}
		seen = append(seen, msg)
	}
}
