package core

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOpacityMigration(t *testing.T) {
	for _, tc := range []struct {
		source    string
		automatic bool
		manual    int
	}{
		{`{"version":2}`, true, 70},
		{`{"version":2,"opacity":100}`, true, 70},
		{`{"version":2,"opacity":44}`, false, 44},
		{`{"version":2,"opacity":100,"auto_opacity":false}`, false, 100},
		{`{"version":2,"opacity":85,"auto_opacity":true}`, true, 85},
	} {
		var s Settings
		if err := json.Unmarshal([]byte(tc.source), &s); err != nil || s.Validate() != nil || s.Alpha != tc.manual || s.AutoOpacity != tc.automatic || !s.NightEyes || s.EyeMode != Delicate {
			t.Fatalf("%s: %+v %v", tc.source, s.Options, err)
		}
	}
	s := Defaults()
	s.AutoOpacity, s.EyeMode, s.Alpha, s.NightEyes, s.NightFrom, s.NightTo = false, Prominent, 100, false, 1217, 523
	for _, profile := range []Settings{s, s.ProfileCopy(), s.Shared(), s.Preset(1)} {
		b, err := json.Marshal(profile)
		if err != nil {
			t.Fatal(err)
		}
		var got Settings
		if err = json.Unmarshal(b, &got); err != nil || got.Validate() != nil || got.AutoOpacity || got.EyeMode != Prominent || got.Alpha != 100 || got.NightEyes || got.NightFrom != 1217 || got.NightTo != 523 {
			t.Fatal("round trip", err, got.Options)
		}
	}
	for _, data := range []string{`{"version":2,"eye_mode":3}`, `{"version":2,"night_to":1440}`, `{"version":2,"night_from":-1}`, `{"version":2,"opacity":0}`} {
		var bad Settings
		if err := json.Unmarshal([]byte(data), &bad); err == nil && bad.Validate() == nil {
			t.Fatal("accepted", data)
		}
	}
}
func TestNightHours(t *testing.T) {
	s := Defaults()
	at := func(h, m int) bool { return s.NightAt(time.Date(2026, 12, 24, h, m, 0, 0, time.Local)) }
	if !at(22, 0) || at(21, 59) || !at(0, 0) || !at(6, 59) || at(7, 0) {
		t.Fatal("night boundary")
	}
	s.NightFrom, s.NightTo = 546, 600
	if at(9, 5) || !at(9, 6) || !at(9, 59) || at(10, 0) {
		t.Fatal("daytime")
	}
	s.NightTo = s.NightFrom
	if !at(12, 0) || !at(0, 0) {
		t.Fatal("all day")
	}
	s.NightEyes = false
	if at(12, 0) {
		t.Fatal("night off")
	}
}
func TestSmoothEyeFade(t *testing.T) {
	s := Defaults()
	if in, out := s.FadeTimes(); in != 400*time.Millisecond || out != 500*time.Millisecond {
		t.Fatal(in, out)
	}
	for _, mode := range []int{Delicate, Standard, Prominent} {
		s.EyeMode = mode
		in, out := s.FadeTimes()
		for _, duration := range []time.Duration{time.Second, 3 * time.Second, 10 * time.Second} {
			f := func(t time.Duration) float64 { return s.EyeFade(t, duration) }
			if f(0) != 0 || f(in) != 1 || f(in/2) != .5 || f(duration-out) != 1 || f(duration-out/2) != .5 || f(duration) != 0 {
				t.Fatal("envelope", mode, duration)
			}
			for x := time.Millisecond; x <= duration; x += time.Millisecond {
				u, v := f(x-time.Millisecond), f(x)
				if v < 0 || v > 1 || x <= in && v < u || x > duration-out && v > u || v-u > .008 || u-v > .008 {
					t.Fatal("jump", mode, duration, x, u, v)
				}
			}
		}
	}
	s.Reduced = true
	if s.EyeFade(0, time.Second) != 1 {
		t.Fatal("static mode must be visible on first frame")
	}
}
