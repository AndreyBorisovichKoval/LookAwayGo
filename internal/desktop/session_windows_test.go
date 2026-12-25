package desktop

import (
	"testing"
	"time"

	"lookawaygo/internal/core"
)

// Send notifications only to our hidden window. Never lock or suspend the host.
func testSessionEvents(t *testing.T, a *app) {
	t.Helper()
	before := a.plan
	defer func() { a.plan = before; a.Paused = before.Paused() }()
	for _, tc := range []struct {
		name            string
		msg, stop, wake uintptr
	}{
		{"unlock", 0x2b1, 7, 8}, {"resume", 0x218, 4, 7}, {"auto-resume", 0x218, 4, 18},
	} {
		// Keep synchronous messages on the window owner's locked OS thread.
		for _, d := range []time.Duration{time.Hour, 0} {
			now := time.Now()
			a.plan.Reset(now, a.Config)
			a.plan.Snooze(core.Blink, now, a.Config)
			a.plan.Pause(now, d)
			a.Paused = true
			want := a.plan
			user("SendMessageW", a.h, tc.msg, tc.stop, 0)
			user("SendMessageW", a.h, tc.msg, tc.wake, 0)
			if a.plan.PausedAt != want.PausedAt || a.plan.ResumeAt != want.ResumeAt || !a.Paused || a.plan.Due[core.Blink] != want.Due[core.Blink] {
				t.Errorf("pause %s lost after %s", d, tc.name)
			}
		}
	}
	now := time.Now()
	a.plan.Reset(now, a.Config)
	a.Paused = false
	a.plan.Snooze(core.Far, now, a.Config)
	want := a.plan.Due[core.Far]
	user("SendMessageW", a.h, 0x2b1, 7, 0)
	user("SendMessageW", a.h, 0x218, 4, 0)
	user("SendMessageW", a.h, 0x218, 18, 0)
	if !a.locked || a.sleeping {
		t.Fatal("machine resumed while still locked")
	}
	user("SendMessageW", a.h, 0x2b1, 8, 0)
	if a.locked || a.sleeping || !a.plan.Due[core.Far].Equal(want) {
		t.Fatal("overlapping power and lock notifications")
	}
	after := a.plan
	user("SendMessageW", a.h, 0x218, 7, 0)
	if a.plan != after {
		t.Fatal("duplicate resume reset the clocks")
	}
}

func TestWorkWhileBlinking(t *testing.T) {
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	a := &app{}
	a.Config = core.Defaults()
	a.Config.Stats, a.Config.ReadMode, a.Config.Limit = true, true, 60
	a.History = core.Stats{}
	a.limit.Day = now.Format(time.DateOnly)
	a.plan.Reset(now, a.Config)
	a.nextWork = now
	a.running = &reminder{k: core.Blink, started: now, previous: now, duration: 3 * time.Second, count: 2, reduced: true}
	for i := range 30 {
		a.tick(now.Add(time.Duration(i) * 100 * time.Millisecond))
	}
	if d := a.History.Summary(now, 1); d.Work != 3 || d.Rest != 0 || a.limit.Seconds != 3 {
		t.Fatalf("work=%d, rest=%d, limit=%d", d.Work, d.Rest, a.limit.Seconds)
	}
}

func TestBlinkAccountingAtMidnight(t *testing.T) {
	now := time.Date(2026, 12, 25, 23, 59, 59, 0, time.Local)
	a := &app{}
	a.Config = core.Defaults()
	a.Config.Limit = 1
	a.Config.Stats = true
	a.History = core.Stats{}
	a.recordWork(now, 0)
	a.recordWork(now.Add(time.Second), 0)
	a.recordWork(now.Add(2*time.Second), time.Hour)
	if a.limit.Seconds != 1 || a.History.Summary(now.Add(time.Second), 2).Work != 2 {
		t.Fatal(a.limit, a.History)
	}
}

// Exercise the same save and tick paths as the panel, on a hidden HWND
// with the temporary configuration from TestNativeHiddenWindows.
func testChangedTimers(t *testing.T, a *app) {
	t.Helper()
	before, plan, limit := a.Config.Clone(), a.plan, a.limit
	defer func() {
		a.cancel()
		a.save(before)
		a.plan, a.limit = plan, limit
	}()
	for _, change := range []string{"interval", "lead", "blinkLead"} {
		s := before.Clone()
		s.NoticeBlink = 5
		if !a.save(s) {
			t.Fatal("fixture")
		}
		k := core.Far
		if change == "blinkLead" {
			k = core.Blink
		}
		a.running = &reminder{k: k, warning: true, duration: 5 * time.Second}
		switch change {
		case "interval":
			s.Timers[k].Minutes++
		case "lead":
			s.Warning = 0
		case "blinkLead":
			s.NoticeBlink = 0
		}
		if !a.save(s) || a.running != nil {
			t.Errorf("%s: old warning still active", change)
		}
		a.cancel()
	}
	now := time.Now()
	s := before.Clone()
	s.Limit = 60
	a.save(s)
	a.limit = core.LimitState{Day: now.Format(time.DateOnly), Seconds: 3600}
	a.running = &reminder{k: core.Walk, daily: true}
	s.Timers[core.Walk].Disabled = true
	if !a.save(s) || a.running == nil {
		t.Error("walk switch dismissed daily limit")
	}
	s.Timers[core.Walk].Disabled = false
	a.save(s)
	a.running = &reminder{k: core.Walk, daily: true}
	s.Limit = 0
	if !a.save(s) || a.running != nil {
		t.Error("disabled limit still displayed")
	}
	a.cancel()
	s.Limit = 60
	a.save(s)
	a.running = &reminder{k: core.Walk, daily: true}
	a.tick(now.AddDate(0, 0, 1))
	if a.running != nil {
		t.Error("yesterday's daily limit still displayed")
	}
}

func testResponses(t *testing.T, a *app) {
	t.Helper()
	before, plan, history := a.Config, a.plan, a.History
	defer func() {
		a.cancel()
		a.Config, a.plan, a.History = before, plan, history
	}()
	a.Config = core.Defaults()
	a.Config.Stats, a.Config.Quiet, a.Config.Snooze = true, true, 60
	a.History = core.Stats{}
	a.plan.Reset(time.Now(), a.Config)
	// Use the hotkey message and the actual button handler on the same
	// plan. Avoid visible notifications, real keystrokes and audio.
	for range 2 {
		a.running = &reminder{k: core.Blink, duration: 3 * time.Second}
		user("SendMessageW", a.h, 0x312, 1, 0)
		if a.running != nil {
			t.Fatal("snooze hotkey did not close reminder")
		}
	}
	want := a.plan.Due[core.Blink]
	a.running = &reminder{k: core.Far, duration: 20 * time.Second}
	a.respond("done")
	if !a.plan.Due[core.Blink].Equal(want) || time.Until(want) < 59*time.Minute {
		t.Fatal("lost blink snooze")
	}
	// An expiring blink should write a completed cue, not a break.
	now := time.Now()
	start := now.Add(-3 * time.Second)
	a.running = &reminder{k: core.Blink, duration: 3 * time.Second, started: start, previous: start, reduced: true}
	a.refreshReminder(now)
	var stored core.Stats
	if err := core.Read(a.path("stats.json"), &stored); err != nil {
		t.Fatal(err)
	}
	if d := stored.Summary(time.Now(), 2); d.Deferred != 2 || d.Completed[core.Blink] != 1 || d.Completed[core.Far] != 1 || d.Rest != 20 {
		t.Fatalf("statistics on disk: %+v", d)
	}
}
