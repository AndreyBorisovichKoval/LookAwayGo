package core

import (
	"testing"
	"time"
)

func TestLaterSurvivesOtherBreaks(t *testing.T) {
	s := Defaults()
	s.Snooze = 60
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	for _, pair := range [][2]Kind{{Blink, Far}, {Blink, Walk}, {Far, Walk}} {
		k, completed := pair[0], pair[1]
		var p Schedule
		p.Reset(start, s)
		p.Snooze(k, start, s)
		until := p.Due[k]
		p.Complete(completed, start.Add(5*time.Minute), s)
		if !p.Due[k].Equal(until) || !p.snoozed[k] {
			t.Errorf("%v after %v: due %s, want %s", k, completed, p.Due[k], until)
		}
		// Once the deferred deadline has passed, a bigger break still covers it.
		p.Complete(completed, until, s)
		if p.snoozed[k] || !p.Due[k].Equal(until.Add(s.At(k).Interval())) {
			t.Fatal("expired snooze was retained")
		}
	}
}

func TestBlinkIsNotRest(t *testing.T) {
	now := time.Now()
	h := Stats{}
	for range 100 {
		h.Record(now, Blink, "done", 3, 0)
	}
	h.Record(now, Blink, "later", 3, 0)
	h.Record(now, Far, "done", 20, 0)
	h.Record(now, Walk, "done", 300, 0)
	day := h.Summary(now, 1)
	if day.Rest != 320 || day.Completed[Blink] != 100 || day.Deferred != 1 {
		t.Fatalf("wrong break totals: %+v", day)
	}
}

func TestReturnFromSleep(t *testing.T) {
	s := Defaults()
	s.Snooze = 60
	start := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	var p Schedule
	p.Reset(start, s)
	p.Snooze(Blink, start, s)
	p.Return(start.Add(5*time.Minute), s)
	if p.Due[Blink] != start.Add(time.Hour) || p.Due[Far] != start.Add(25*time.Minute) {
		t.Fatal("return lost the explicit deadline or failed to refresh ordinary timers")
	}
	p.Pause(start.Add(6*time.Minute), 30*time.Minute)
	paused := p
	p.Return(start.Add(20*time.Minute), s)
	if p != paused {
		t.Fatal("return shortened a pause")
	}
	// The pause expired at 10:36. Only the actual 30-minute pause shifts
	// the snooze, even if we next see the desktop at 10:45.
	p.Return(start.Add(45*time.Minute), s)
	if p.Paused() || p.Due[Blink] != start.Add(90*time.Minute) || p.Due[Walk] != start.Add(75*time.Minute) {
		t.Fatal("expired pause", p)
	}
	wake := start.Add(2 * time.Hour)
	p.Return(wake, s)
	if _, _, ok := p.Advance(wake, s, 0, Allow); ok || p.Due[Blink] != wake.Add(30*time.Second) || p.snoozed[Blink] {
		t.Fatal("stale reminder on wake", p)
	}
}

func TestSnoozeSurvivesIdleAndRepeatedBreaks(t *testing.T) {
	s := Defaults()
	s.Snooze = 60
	s.Timers[Blink].Counting = 2
	var p Schedule
	start := time.Now()
	p.Reset(start, s)
	p.Snooze(Blink, start, s)
	p.Advance(start.Add(6*time.Minute), s, 6*time.Minute, Allow)
	p.Advance(start.Add(7*time.Minute), s, 0, Allow)
	want := start.Add(66 * time.Minute)
	if !p.Due[Blink].Equal(want) {
		t.Fatal("combined idle mode lost snooze", p.Due[Blink])
	}
	s.Snooze = 5
	p.Snooze(Walk, start.Add(10*time.Minute), s)
	p.Complete(Walk, start.Add(16*time.Minute), s)
	if !p.Due[Blink].Equal(want) {
		t.Fatal("shorter snooze overwrote longer one")
	}
	p.Reset(start, s)
	if p.snoozed[Blink] || p.Paused() {
		t.Fatal("explicit reset must still clear the plan")
	}
}
