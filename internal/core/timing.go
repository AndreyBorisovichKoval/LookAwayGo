package core

import (
	"encoding/json"
	"errors"
)

type Range struct{ Min, Max int }

func (r Range) Has(n int) bool  { return n >= r.Min && n <= r.Max }
func (r Range) Clamp(n int) int { return max(r.Min, min(r.Max, n)) }

type Timing struct{ Interval, Duration Range }

// Blink intervals are in seconds, other intervals in minutes.
// Durations always retain second precision, including imported walks.
func Limits(k Kind) Timing {
	switch k {
	case Blink:
		return Timing{Range{5, 120}, Range{1, 10}}
	case Far:
		return Timing{Range{5, 60}, Range{10, 120}}
	case Walk:
		return Timing{Range{10, 120}, Range{60, 1800}}
	default:
		return Timing{Range{1, 240}, Range{1, 3600}}
	}
}

var intensities = [...]struct{ every, width, duration, count int }{
	{60, 35, 2, 2}, {30, 75, 3, 2}, {15, 85, 2, 2}, {8, 40, 1, 1},
}

func (s *Settings) SetIntensity(i int) {
	s.CustomBlink = i == len(intensities)
	if i < 0 || i >= len(intensities) {
		return
	}
	d := intensities[i]
	t := s.At(Blink)
	t.EverySec, t.Seconds, s.WidthPercent, s.Count = d.every, d.duration, d.width, d.count
	s.NoticeBlink = min(t.EverySec/2, s.NoticeBlink)
}
func (s Settings) Intensity() int {
	t := s.Timers[Blink]
	if !s.CustomBlink {
		for i, d := range intensities {
			if t.EverySec == d.every && s.WidthPercent == d.width && t.Seconds == d.duration && s.Count == d.count {
				return i
			}
		}
	}
	return len(intensities)
}
func (s *Settings) AdjustBlink(key string) {
	t := s.At(Blink)
	if key == "blinks" {
		t.Seconds = max(t.Seconds, s.Count)
		t.EverySec = max(t.EverySec, t.Seconds+1)
	}
	t.Seconds = min(t.Seconds, t.EverySec-1)
	s.Count = min(s.Count, t.Seconds)
	s.NoticeBlink = min(t.EverySec/2, s.NoticeBlink)
}

// Decode here so imports, startup and arbitrary named profiles migrate alike.
// Decode over defaults for fields missing from early releases. Never repair
// a corrupt v2 file silently or write back merely because it was opened.
func (s *Settings) UnmarshalJSON(data []byte) error {
	type raw Settings
	var meta struct {
		Version     int   `json:"version"`
		OldWidth    int   `json:"eye_width_dip"`
		Opacity     *int  `json:"opacity"`
		AutoOpacity *bool `json:"auto_opacity"`
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return err
	}
	v := Defaults()
	// Configurations saved before 1.0 have no soft_auto. Preserve their
	// original background response and manual slider until explicitly reset.
	v.SoftAuto, v.Alpha = false, 70
	if meta.Version == 1 {
		v.Timers[0] = Timer{Minutes: 5, Seconds: 6}
		v.Count = 5
	}
	if err := json.Unmarshal(data, (*raw)(&v)); err != nil {
		return err
	}
	// Old releases always wrote 100 by default. Keep deliberate lower
	// opacity settings manual, including in saved and imported profiles.
	if meta.AutoOpacity == nil && meta.Opacity != nil {
		if *meta.Opacity == 100 {
			v.Alpha = 70
		} else {
			v.AutoOpacity = false
		}
	}
	switch meta.Version {
	case 1:
		b := v.At(Blink)
		if v.Count < 1 || v.Count > 12 || b.Seconds < v.Count || b.Seconds > 60 || v.NoticeBlink < 0 || v.NoticeBlink > 60 {
			return errors.New(v.Tr("повреждены прежние настройки моргания", "Invalid previous blink settings"))
		}
		for i, t := range v.Timers {
			if !t.valid() {
				return errors.New(v.Tr("повреждены прежние настройки таймера", "Invalid previous timer settings"))
			}
			lim := Limits(Kind(i))
			if i != 0 {
				v.Timers[i].Minutes = lim.Interval.Clamp(t.Minutes)
			}
			v.Timers[i].Seconds = lim.Duration.Clamp(t.Seconds)
		}
		if b.Minutes == 5 {
			b.EverySec = 30
		} else {
			b.EverySec = Limits(Blink).Interval.Clamp(b.Minutes * 60)
		}
		b.Minutes = 0
		if b.Seconds == 6 && v.Count == 5 {
			b.Seconds, v.Count = 3, 2
		}
		v.Count = min(5, v.Count)
		v.AdjustBlink("interval")
		if meta.OldWidth != 0 && meta.OldWidth != 240 {
			if meta.OldWidth < 120 || meta.OldWidth > 480 {
				return errors.New(v.Tr("неизвестная ширина глаз", "Unknown eye width"))
			}
			v.WidthPercent, v.Size = 0, meta.OldWidth
		}
		v.Version = 2
	case 2:
	default:
		return errors.New(v.Tr("неизвестная версия настроек", "Unknown settings version"))
	}
	*s = v
	return nil
}
