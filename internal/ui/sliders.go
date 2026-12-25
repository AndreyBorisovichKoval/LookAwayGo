package ui

import (
	"fmt"
	"image"
	"lookawaygo/internal/core"
	"strconv"
)

func IntensityNames(s core.Settings) []string {
	return []string{s.Tr("Деликатный", "Gentle"), s.Tr("Сбалансированный", "Balanced"), s.Tr("Настойчивый", "Insistent"), s.Tr("Интенсивный", "Intensive"), s.Tr("Свой", "Custom")}
}

var Widths = [...]int{480, 800, 1280, 1440}

func SizeNames(s core.Settings) []string {
	return []string{s.Tr("Авто · 75%", "Auto · 75%"), s.Tr("Компактный", "Compact") + " · 480 × 240", s.Tr("Средний", "Medium") + " · 800 × 400", s.Tr("Большой", "Large") + " · 1280 × 640", s.Tr("Огромный", "Huge") + " · 1440 × 720", s.Tr("Максимум · 90%", "Maximum · 90%"), s.Tr("Своя доля экрана", "Custom percentage"), s.Tr("Своя ширина в px", "Custom pixels")}
}
func SizeIndex(s core.Settings) int {
	switch s.WidthPercent {
	case 75:
		return 0
	case 90:
		return 5
	case 0:
		for i, n := range Widths {
			if n == s.Size {
				return i + 1
			}
		}
		return 7
	default:
		return 6
	}
}
func sizeName(s core.Settings) string { return SizeNames(s)[SizeIndex(s)] }
func timerText(s core.Settings, t core.Timer) string {
	mins, secs := s.Tr(" мин", " min"), s.Tr(" с", " s")
	every := strconv.Itoa(t.Minutes) + mins
	if t.EverySec > 0 {
		every = strconv.Itoa(t.EverySec) + secs
	}
	return every + "  ·  " + durationText(s, t.Seconds)
}
func durationText(s core.Settings, n int) string {
	secs, mins := s.Tr(" с", " s"), s.Tr(" мин", " min")
	if n < 60 {
		return strconv.Itoa(n) + secs
	}
	if n%60 == 0 {
		return strconv.Itoa(n/60) + mins
	}
	return fmt.Sprintf("%d%s %d%s", n/60, mins, n%60, secs)
}
func (f Field) Numeric() bool { return f.Num != nil && len(f.Choices) == 0 }
func (f Field) Unit() string  { return f.Value[len(strconv.Itoa(*f.Num)):] }
func (f Field) Slide(rect image.Rectangle, x int) int {
	pad := rect.Dy() * 9 / 34
	rect.Min.X += pad
	rect.Max.X -= pad
	span := max(1, rect.Dx()-1)
	return f.Low + (max(0, min(span, x-rect.Min.X))*(f.High-f.Low)+span/2)/span
}
func (p Panel) Number(s *core.Settings, key string) (Field, bool) {
	for _, f := range p.Fields(s) {
		if f.Key == key && f.Numeric() {
			return f, true
		}
	}
	return Field{}, false
}

func (v *panelView) timerControls(s core.Settings, k core.Kind) {
	v.button(v.w-351, 99, 135, 41, s.Tr("По умолчанию", "Defaults"), "resettime", false)
	vals := []int{15, 30, 45, 60}
	unit := s.Tr(" мин", " min")
	n := s.At(k).Minutes
	switch k {
	case core.Blink:
		vals = []int{10, 15, 30, 60}
		unit = s.Tr(" с", " s")
		n = s.At(k).EverySec
	case core.Far:
		vals = []int{10, 15, 20, 30}
	}
	v.text(s.Tr("Интервал", "Interval"), 48, 204, 15, true, v.Muted, 0)
	w := (v.w - 206) / 4
	for i, val := range vals {
		v.button(159+float64(i)*w, 186, w-9, 36, strconv.Itoa(val)+unit, fmt.Sprintf("quick:%d", val), val == n)
	}
	v.fields(32, 234, v.w-64, v.Panel.Fields(&s))
}

// Physical pixel bounds follow the track so dragging works at fractional DPI.
func (v *panelView) numberRow(f Field, x, y, w, h float64) {
	mid := y + h/2
	compact := w < 500
	left, right := x+218, x+w-220
	if compact {
		left = x + 179
		right = x + w - 195
	}
	if f.Key == "opacity" {
		left = x + 108
	}
	if v.Page == "timers" {
		left = x + 226
		right = x + w - 243
	}
	label := f.Title
	if compact {
		if f.Key == "grace" {
			label = v.Config.Tr("Допуск ввода", "Input tolerance")
		}
		if f.Key == "limit" {
			label = v.Config.Tr("Лимит дня (0 выкл.)", "Limit (0 off)")
		}
		if f.Key == "snooze" {
			label = v.Config.Tr("Отсрочка", "Snooze")
		}
		if f.Key == "dim" {
			label = v.Config.Tr("Затемнение", "Dimming")
		}
	}
	sz := 15.
	if compact {
		sz = 13
	}
	sz = v.fitText(label, sz, left-x-22)
	if v.Page == "timers" {
		units := f.Unit()
		hint := fmt.Sprintf("%d–%d%s", f.Low, f.High, units)
		if v.Selected == core.Walk && f.Key == "duration" {
			hint = v.Config.Tr("1–30 мин", "1–30 min")
			f.Value = durationText(v.Config, *f.Num)
		}
		v.text(label, x+15, mid-9, sz, true, v.Ink, 0)
		v.text(hint, x+15, mid+10, 13, false, v.Muted, 0)
	} else {
		v.text(label, x+15, mid, sz, true, v.Ink, 0)
	}
	slider := "slide:" + f.Key
	pos := left + (right-left)*float64(*f.Num-f.Low)/float64(max(1, f.High-f.Low))
	v.Rect(left, mid-3, right-left, 6, 3, v.Border)
	if pos > left {
		v.Rect(left, mid-3, pos-left, 6, 3, v.Accent)
	}
	if v.Hover == slider {
		v.Dot(pos, mid, 14, v.Soft)
	}
	v.Dot(pos, mid, 9, v.Accent)
	v.Dot(pos, mid, 4, v.On)
	v.hit(left-9, mid-17, right-left+18, 34, slider)
	v.button(right+16, mid-16, 32, 32, "−", "dec:"+f.Key, false)
	v.button(x+w-44, mid-16, 32, 32, "+", "inc:"+f.Key, false)
	valX, valW := right+51, x+w-98-right
	v.Rect(valX, mid-16, valW, 32, 9, v.Soft)
	v.text(f.Value, valX+valW/2, mid, 14, true, v.Accent, 1)
	v.hit(valX, mid-16, valW, 32, "opt:"+f.Key)
}
