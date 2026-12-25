package core

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestTimingProfilesAndBounds(t *testing.T) {
	s := Defaults()
	if s.Intensity() != 1 || s.At(Blink).Interval() != 30*time.Second || s.WidthPercent != 75 || s.Count != 2 || s.BlinkSound {
		t.Fatal(s)
	}
	for i := 0; i < 5; i++ {
		s.SetIntensity(i)
		if err := s.Validate(); err != nil || s.Intensity() != i {
			t.Fatal(i, s, err)
		}
	}
	for i := range 4 {
		if err := s.Preset(i).Validate(); err != nil {
			t.Fatal(i, err)
		}
	}
	for k := Blink; k <= Walk; k++ {
		lim := Limits(k)
		for _, duration := range []bool{true, false} {
			r := lim.Interval
			if duration {
				r = lim.Duration
			}
			for _, n := range []int{r.Min - 1, r.Min, r.Max, r.Max + 1} {
				cfg := Defaults()
				cfg.Count = 1
				tm := cfg.At(k)
				switch {
				case duration:
					tm.Seconds = n
				case k == Blink:
					tm.EverySec = n
				default:
					tm.Minutes = n
				}
				if (cfg.Validate() == nil) != r.Has(n) {
					t.Error(k, duration, n)
				}
			}
		}
	}
	s = Defaults()
	s.Timers[Blink].EverySec = 5
	s.Timers[Blink].Seconds = 10
	s.Count = 5
	s.NoticeBlink = 60
	s.AdjustBlink("interval")
	if s.Count != 4 || s.Timers[Blink].Seconds != 4 || s.NoticeBlink != 2 || s.Validate() != nil {
		t.Fatal(s)
	}
	s.Count = 5
	s.AdjustBlink("blinks")
	if s.Timers[Blink].EverySec != 6 || s.Validate() != nil {
		t.Fatal(s)
	}
}
func TestSecondIntervalAndSnooze(t *testing.T) {
	s := Defaults()
	now := time.Now()
	var p Schedule
	p.Reset(now, s)
	if _, _, ok := p.Advance(now.Add(29*time.Second), s, 0, Allow); ok {
		t.Fatal("early")
	}
	start := now.Add(30 * time.Second)
	if k, warn, ok := p.Advance(start, s, 0, Allow); !ok || warn || k != Blink {
		t.Fatal("missing blink")
	}
	p.BlinkDone(start, start.Add(3*time.Second), s)
	if p.Due[Blink] != now.Add(time.Minute) {
		t.Fatal("duration added to interval")
	}
	for i := range 3 {
		at := p.Due[Blink]
		p.Snooze(Blink, at, s)
		if p.Due[Blink] != at.Add(5*time.Minute) {
			t.Fatal("snooze", i)
		}
	}
}
func TestLegacyProfileMigration(t *testing.T) {
	var p map[string]Settings
	raw := []byte(`{"work":{"version":1,"eye_width_dip":240,"style":"auto","excluded":["lynx"],"timers":[{"interval_minutes":5,"duration_seconds":6,"disabled":true},{"interval_minutes":2,"duration_seconds":300},{"interval_minutes":60,"duration_seconds":3,"off_until":"2027-01-01"}]}}`)
	if err := json.Unmarshal(raw, &p); err != nil {
		t.Fatal(err)
	}
	s := p["work"]
	if err := s.Validate(); err != nil || s.At(Blink).EverySec != 30 || !s.At(Blink).Disabled || s.At(Walk).Until != "2027-01-01" || s.At(Walk).Seconds != 60 || s.At(Far).Minutes != 5 || s.WidthPercent != 75 || s.Count != 2 || slices.Contains(s.Pool(), "lynx") {
		t.Fatal(s, err)
	}
	if json.Unmarshal([]byte(`{"version":9}`), &s) == nil {
		t.Fatal("future schema")
	}
}
