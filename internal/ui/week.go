package ui

import (
	"fmt"
	"lookawaygo/internal/core"
	"lookawaygo/internal/paint"
	"strconv"
	"strings"
)

const HoursSection = 3

func (v *panelView) scheduleHint() string {
	tr := v.Config.Tr
	if !v.Config.Hours {
		return tr("Расписание выключено. Напоминания доступны в любое время.", "Schedule off. Reminders can appear at any time.")
	}
	if v.WorkDay == 0 {
		return tr("Общий график действует в рабочие дни без индивидуальных настроек.", "Shared hours apply to workdays without a custom shift.")
	}
	if _, ok := v.Config.Week[v.WorkDay]; ok {
		return tr("Индивидуальный график. Вернуться к общему можно в списке смен.", "Custom hours. Choose the shared schedule from the shift list to reset.")
	}
	return tr("Пока действует общий график. Изменения затронут только выбранный день.", "Using shared hours. Edits apply only to the selected day.")
}

var Shifts = [...][2]int{{480, 1020}, {540, 1080}, {600, 1140}, {1320, 360}, {0, 0}}

func ShiftNames(s core.Settings) []string {
	tr := s.Tr
	return []string{"08:00 – 17:00", "09:00 – 18:00", "10:00 – 19:00", tr("Ночная", "Night shift") + "  ·  22:00 – 06:00", tr("Круглосуточно", "All day"), tr("Свой график…", "Custom shift…")}
}
func ShiftChoices(s core.Settings, day int) ([]string, int) {
	names := ShiftNames(s)
	selected := ShiftIndex(s.ShiftFor(day))
	if day > 0 {
		names = append(names, s.Tr("Как в общем графике", "Use shared schedule"))
		if _, custom := s.Week[day]; !custom {
			selected = len(names) - 1
		}
	}
	return names, selected
}
func ShiftIndex(w core.Shift) int {
	if w.From == w.To {
		return 4
	}
	for i, p := range Shifts {
		if p[0] == w.From && p[1] == w.To {
			return i
		}
	}
	return 5
}
func shiftName(s core.Settings, w core.Shift) string {
	i := ShiftIndex(w)
	if i == 3 {
		return s.Tr("Ночная", "Night shift")
	}
	return ShiftNames(s)[i]
}
func weekSummary(s core.Settings) string {
	days := DayNames(s)
	switch s.Days {
	case 31:
		return days[0] + " – " + days[4]
	case 127:
		return s.Tr("Каждый день", "Every day")
	case 96:
		return days[5] + " – " + days[6]
	}
	var names []string
	for i, d := range days {
		if s.Days&(1<<i) != 0 {
			names = append(names, d)
		}
	}
	if len(names) > 4 {
		return fmt.Sprintf(s.Tr("Дней в неделю · %d", "Days per week · %d"), len(names))
	}
	return strings.Join(names, " ")
}
func (v *panelView) arrow(x, y float64, col int) {
	v.Line(x-4, y-2, x, y+2, 1.8, col)
	v.Line(x, y+2, x+4, y-2, 1.8, col)
}
func (v *panelView) switchAt(x, y float64, on bool) {
	ink, dx := v.Border, 0.
	if on {
		ink, dx = v.Accent, 18
	}
	v.Rect(x, y, 42, 24, 12, ink)
	v.Dot(x+12+dx, y+12, 9, v.Paper)
}

func (v *panelView) hoursSettings(x, w float64) {
	s := v.Config
	tr := s.Tr
	day := v.WorkDay
	shift := s.ShiftFor(day)
	short := w < 500
	// The switch only enables the filter. Editing a schedule never silently
	// turns reminders on or off.
	v.Rect(x, 188, w, 62, 16, v.Paper)
	v.switchAt(x+15, 207, s.Hours)
	v.text(tr("Только в рабочее время", "Only in work hours"), x+69, 218, 15, true, v.Ink, 0)
	v.hit(x, 188, w-177, 62, "opt:hours")
	v.drop(x+w-171, 199, 157, 40, weekSummary(s), "opt:days", false)
	tabs := append([]string{tr("Общий", "Shared")}, DayNames(s)...)
	cw := (w - 42 - 28) / 8
	xx := x
	for i, label := range tabs {
		key := "day:" + strconv.Itoa(i)
		width := cw
		if i == 0 {
			width += 28
		}
		active := i == 0 || s.Days&(1<<(i-1)) != 0
		bg, fg := v.Paper, v.Ink
		if !active {
			bg, fg = v.Border, v.Muted
		}
		if day == i {
			bg, fg = v.Accent, v.On
		} else if v.Hover == key {
			bg = v.Soft
		}
		v.Rect(xx, 261, width, 45, 11, bg)
		v.text(label, xx+width/2, 282, 15, true, fg, 1)
		if _, custom := s.Week[i]; custom {
			col := v.Accent
			if day == i {
				col = v.On
			}
			v.Dot(xx+width/2, 299, 2.4, col)
		}
		v.hit(xx, 261, width, 45, key)
		xx += width + 6
	}

	v.Rect(x, 317, w, 285, 17, v.Paper)
	left := x + 16
	if day == 0 {
		v.text(tr("Общий график", "Shared schedule"), left, 351, 17, true, v.Ink, 0)
	} else {
		active := s.Days&(1<<(day-1)) != 0
		v.switchAt(left, 339, active)
		label := tr("Рабочий день", "Work day")
		if !active {
			label = tr("Выходной", "Day off")
		}
		v.text(label, left+50, 350, 14, true, v.Ink, 0)
		v.hit(left, 330, 156, 42, "opt:workday")
	}
	tw := 184.
	copyWidth := 150.
	if short {
		tw = 139
		copyWidth = 111
	}
	v.drop(x+w-tw-copyWidth-24, 331, tw, 40, shiftName(s, shift), "opt:template", false)
	copyKey := "opt:copyshift"
	v.Rect(x+w-16-copyWidth, 331, copyWidth, 40, 10, v.Soft)
	v.text(tr("Копировать", "Copy"), x+w-16-copyWidth/2, 350, 14, true, v.Accent, 1)
	v.hit(x+w-16-copyWidth, 331, copyWidth, 40, copyKey)

	v.Rect(left, 385, w-32, 1, 0, v.Border)
	iw := (w - 32 - 36) / 4
	lunchX := left + (iw+12)*2
	v.text(tr("Начало", "Start"), left+2, 408, 14, true, v.Muted, 0)
	v.text(tr("Окончание", "End"), left+iw+14, 408, 14, true, v.Muted, 0)
	lunchLabel := tr("Обед", "Lunch")
	if shift.Lunch {
		v.Dot(lunchX+6, 409, 4.5, v.lunchColor())
		v.text(lunchLabel, lunchX+17, 408, 14, true, v.Muted, 0)
	} else {
		v.text(lunchLabel, lunchX+2, 408, 14, true, v.Muted, 0)
	}
	v.switchAt(x+w-59, 396, shift.Lunch)
	v.hit(lunchX, 390, 2*iw+12, 36, "opt:lunch")
	for i, key := range []string{"from", "to", "lunchfrom", "lunchto"} {
		tm := [...]int{shift.From, shift.To, shift.LunchFrom, shift.LunchTo}[i]
		value := TimeOfDay(tm)
		if i >= 2 && !shift.Lunch {
			value = "– – : – –"
		}
		v.drop(left+float64(i)*(iw+12), 429, iw, 48, value, "opt:"+key, true)
	}
	off := day > 0 && s.Days&(1<<(day-1)) == 0
	v.timeline(left, 510, w-32, shift, off)
	a, b := shift.Span()
	duration := b - a
	if shift.Lunch {
		l, r := shift.LunchSpan()
		duration -= r - l
	}
	length := fmt.Sprintf(tr("В работе · %d ч %02d мин", "Work · %d h %02d min"), duration/60, duration%60)
	dot, ink := v.Accent, v.Ink
	if off {
		length, dot, ink = tr("Выходной", "Day off"), v.Muted, v.Muted
	}
	v.Dot(left+5, 572, 4.5, dot)
	v.text(length, left+17, 571, 14, true, ink, 0)
	note := tr("В пределах дня", "Same day")
	if shift.From > shift.To {
		note = tr("До следующего дня", "Ends next day")
	} else if shift.From == shift.To {
		note = tr("Круглосуточно", "All day")
	}
	v.text(note, x+w-17, 571, 14, true, v.Muted, 2)

	until := tr("До завтра", "Until tomorrow")
	if s.OffUntil > v.Now.Format("2006-01-02") {
		until = tr("Вернуть", "Restore")
	}
	limit := tr("Лимит дня", "Daily limit")
	if s.Limit > 0 {
		limit += " · " + TimeOfDay(s.Limit)
	}
	bw := (w - 20) / 3
	if short && s.Limit > 0 {
		limit = tr("Лимит", "Limit") + " " + TimeOfDay(s.Limit)
	}
	for i, label := range []string{limit, tr("Режим «Занят»", "Busy mode"), until} {
		key := [...]string{"opt:limit", "busy", "mastertoday"}[i]
		v.button(x+float64(i)*(bw+10), 615, bw, 53, label, key, false)
	}
}

func (v *panelView) drop(x, y, w, h float64, label, key string, big bool) {
	bg, col := v.BG, v.Accent
	if v.Hover == key {
		bg = v.Soft
	}
	v.Rect(x, y, w, h, 10, v.Border)
	v.Rect(x+1, y+1, w-2, h-2, 9, bg)
	size := 14.
	if big {
		size = 21
		if w < 110 {
			size = 17
		}
		col = v.Ink
	}
	if strings.HasPrefix(label, "–") {
		size = 14
		col = v.Muted
	}
	v.text(label, x+w/2-8, y+h/2-1, v.fitText(label, size, w-38), true, col, 1)
	v.arrow(x+w-15, y+h/2, v.Muted)
	v.hit(x, y, w, h, key)
}
func (v *panelView) lunchColor() int {
	if v.Contrast || v.Config.Theme == 3 {
		return v.Ink
	}
	return 0xf3a22d
}

func (v *panelView) daySpan(x, y, w, h float64, a, b, col int) {
	for _, offset := range []int{0, 1440} {
		lo, hi := max(0, a-offset), min(1440, b-offset)
		if hi <= lo {
			continue
		}
		left := x + float64(lo)*w/1440
		width := float64(hi-lo) * w / 1440
		v.Rect(left, y, max(1., width), h, min(h/2, width/2), col)
	}
}

func (v *panelView) timeline(x, y, w float64, shift core.Shift, off bool) {
	v.Rect(x, y, w, 14, 7, v.Border)
	span := func(a, b, col int) { v.daySpan(x, y, w, 14, a, b, col) }
	a, b := shift.Span()
	if off {
		span(a, b, paint.Mix(v.Border, v.Muted, .55))
	} else {
		span(a, b, v.Accent)
		if shift.Lunch {
			lo, hi := shift.LunchSpan()
			span(lo, hi, v.lunchColor())
		}
	}
	for i := 0; i <= 4; i++ {
		tick := x + w*float64(i)/4
		align := 1
		if i == 0 {
			align = 0
		} else if i == 4 {
			align = 2
		} else {
			v.Rect(tick-.5, y-8, 1, 5, 0, paint.Mix(v.Border, v.Muted, .65))
		}
		v.text(fmt.Sprintf("%02d:00", i*6), tick, y+29, 12, false, v.Muted, align)
	}
}
