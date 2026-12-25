package core

import "time"

// These display presets are independent of blink frequency and strictness.
const (
	Delicate = iota
	Standard
	Prominent
)

func (o Options) NightAt(now time.Time) bool {
	if !o.NightEyes {
		return false
	}
	m := 60*now.Hour() + now.Minute()
	if o.NightFrom < o.NightTo {
		return m >= o.NightFrom && m < o.NightTo
	}
	return m >= o.NightFrom || m < o.NightTo
}

func (o Options) FadeTimes() (in, out time.Duration) {
	switch o.EyeMode {
	case Prominent:
		return 220 * time.Millisecond, 300 * time.Millisecond
	case Standard:
		return 320 * time.Millisecond, 400 * time.Millisecond
	default:
		return 400 * time.Millisecond, 500 * time.Millisecond
	}
}

func Ease(t float64) float64 {
	t = max(0., min(1., t))
	return t * t * (3 - 2*t)
}

// Fading affects the eye surface, never the snooze button or the clock.
func (o Options) EyeFade(elapsed, total time.Duration) float64 {
	if o.Reduced {
		return 1
	}
	in, out := o.FadeTimes()
	return Ease(min(float64(elapsed)/float64(in), float64(total-elapsed)/float64(out)))
}
