package core

import "time"

// Shift holds wall-clock minutes. The weekday is the day on which work
// begins. Equal boundaries represent one full calendar day, as in v2.
type Shift struct {
	From      int  `json:"from_minute"`
	To        int  `json:"to_minute"`
	Lunch     bool `json:"lunch_enabled,omitempty"`
	LunchFrom int  `json:"lunch_from"`
	LunchTo   int  `json:"lunch_to"`
}

func (w Shift) Span() (int, int) {
	if w.From == w.To {
		return 0, 1440
	}
	end := w.To
	if end < w.From {
		end += 1440
	}
	return w.From, end
}

// Put a post-midnight lunch on the same axis as the start of the shift.
func (w Shift) LunchSpan() (int, int) {
	start, _ := w.Span()
	a, b := w.LunchFrom, w.LunchTo
	if a < start {
		a += 1440
	}
	if b <= a {
		b += 1440
	}
	return a, b
}
func (w Shift) LunchFits() bool {
	a, b := w.Span()
	x, y := w.LunchSpan()
	return x >= a && y <= b && x < y && y-x < b-a
}
func (w Shift) valid() bool {
	for _, m := range []int{w.From, w.To, w.LunchFrom, w.LunchTo} {
		if m < 0 || m >= 1440 {
			return false
		}
	}
	return !w.Lunch || w.LunchFits()
}

// Suggest a break near the middle of a shift only if the saved lunch
// falls outside the new hours. One-minute shifts cannot include a break.
func (w Shift) WithLunch() Shift {
	if !w.LunchFits() {
		a, b := w.Span()
		if b-a < 2 {
			w.Lunch = false
			return w
		}
		length := min(60, (b-a)/2)
		t := a + (b-a-length)/2
		w.LunchFrom, w.LunchTo = t%1440, (t+length)%1440
	}
	w.Lunch = true
	return w
}

// Day 0 edits the shared shift. Days 1 to 7 are Monday through Sunday.
// Independent copies stay explicit even if their hours currently match.
func (o Options) ShiftFor(day int) Shift {
	if day > 0 {
		if w, ok := o.Week[day]; ok {
			return w
		}
	}
	return o.Shift
}
func (o *Options) SetShift(day int, w Shift) {
	if day == 0 {
		o.Shift = w
		return
	}
	if o.Week == nil {
		o.Week = make(map[int]Shift)
	}
	o.Week[day] = w
}
func (o *Options) CopyShift(source, mask int) {
	w := o.ShiftFor(source)
	for i := 1; i <= 7; i++ {
		if i != source && mask&(1<<(i-1)) != 0 {
			o.SetShift(i, w)
		}
	}
}
func (o Options) HoursAt(now time.Time) (active, lunch bool) {
	if !o.Hours {
		return true, false
	}
	today := (int(now.Weekday()) + 6) % 7
	minute := now.Hour()*60 + now.Minute()
	// If shifts overlap, today's shift takes over at its start.
	for back := 0; back <= 1; back++ {
		day := (today + 7 - back) % 7
		if o.Days&(1<<day) == 0 {
			continue
		}
		w := o.ShiftFor(day + 1)
		a, b := w.Span()
		t := minute + 1440*back
		if t < a || t >= b {
			continue
		}
		x, y := w.LunchSpan()
		if w.Lunch && t >= x && t < y {
			return false, true
		}
		return true, false
	}
	return false, false
}
func (s Settings) InHours(now time.Time) bool { active, _ := s.HoursAt(now); return active }
func (s Settings) OutsideLabel(now time.Time) string {
	if _, lunch := s.HoursAt(now); lunch {
		return s.Tr("Обеденный перерыв", "Lunch break")
	}
	return s.Tr("Вне рабочих часов", "Outside work hours")
}

type LimitState struct {
	Day          string
	Seconds      int
	Acknowledged bool
	Later        time.Time
}

func (l *LimitState) StartDay(now time.Time) {
	if day := now.Format(time.DateOnly); l.Day != day {
		*l = LimitState{Day: day}
	}
}

func (l *LimitState) Due(now time.Time, s Settings) bool {
	l.StartDay(now)
	return s.Limit > 0 && !l.Acknowledged && l.Seconds >= s.Limit*60 && !now.Before(l.Later)
}
