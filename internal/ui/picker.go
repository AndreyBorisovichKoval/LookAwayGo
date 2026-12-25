package ui

import (
	"fmt"
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/paint"
	"strconv"
	"strings"
)

const (
	PickTime = iota
	PickShift
	PickLunch
	PickDuration
	PickDays
	PickCopy
	PickTemplate
	PickerWidth  = 388
	PickerHeight = 474
)

// Draft values never touch the live schedule before the user accepts them.
type Picker struct {
	Mode                int
	Title               string
	Value               [2]int
	Side, Column        int
	Minimum, Maximum    int
	Shift               core.Shift
	Fine                bool
	Mask, Source        int
	Selection           int
	Hover, Focus, Error string
}

func (p Picker) Clock() bool { return !p.Days() && p.Mode != PickTemplate }
func (p Picker) Days() bool  { return p.Mode == PickDays || p.Mode == PickCopy }
func (p Picker) Pair() bool  { return p.Mode == PickShift || p.Mode == PickLunch }
func (p Picker) Step() int {
	if p.Fine {
		return 1
	}
	return 5
}
func cycle(n, limit int) int { return (n%limit + limit) % limit }
func (p Picker) offset(col, delta int) int {
	m := p.Value[p.Side]
	hours := 24
	if p.Mode == PickDuration {
		hours = p.Maximum/60 + 1
	}
	h, mm := m/60, m%60
	if col == 0 {
		h = cycle(h+delta, hours)
	} else {
		mm = cycle(mm+delta, 60)
	}
	value := h*60 + mm
	if p.Mode == PickDuration {
		value = max(p.Minimum, min(value, p.Maximum))
	}
	return value
}
func (p *Picker) Spin(col, delta int) {
	if !p.Clock() {
		return
	}
	p.Error, p.Focus = "", ""
	p.Column = col
	if col == 1 {
		delta *= p.Step()
	}
	p.Value[p.Side] = p.offset(col, delta)
}
func (p Picker) Validate(s core.Settings) string {
	tr := s.Tr
	switch p.Mode {
	case PickDays, PickCopy:
		if p.Mask == 0 {
			return tr("Выберите хотя бы один день", "Select at least one day")
		}
	case PickLunch:
		w := p.Shift
		w.LunchFrom, w.LunchTo = p.Value[0], p.Value[1]
		if !w.LunchFits() {
			return tr("Обед должен быть внутри смены", "Lunch must fit within the shift")
		}
	case PickDuration:
		if p.Value[0] < p.Minimum || p.Value[0] > p.Maximum {
			return tr("Проверьте длительность", "Check the duration")
		}
	}
	return ""
}
func (p *Picker) Select(key string) {
	cmd, value, _ := strings.Cut(key, ":")
	i, _ := strconv.Atoi(value)
	p.Error = ""
	switch cmd {
	case "side":
		p.Side = i
	case "hour":
		p.Spin(0, i)
	case "minute":
		p.Spin(1, i)
	case "step":
		p.Fine = i == 1
	case "mark":
		if i >= 1 && i <= 7 && i != p.Source {
			p.Mask ^= 1 << (i - 1)
		}
	case "mask":
		p.Mask = i
		if p.Source > 0 {
			p.Mask &^= 1 << (p.Source - 1)
		}
	}
}
func PickerImage(t *Type, cfg core.Settings, dark, contrast bool, p Picker, width, height int) (*image.RGBA, []Hit) {
	scale := min(float64(width)/PickerWidth, float64(height)/PickerHeight)
	c := paint.New(width, height, scale)
	t.japanese = cfg.Locale == "ja"
	v := panelView{surface: surface{c, t}, Palette: Theme(dark), Panel: Panel{Config: cfg, Dark: dark, Hover: p.Hover, Focus: p.Focus}, w: PickerWidth, h: PickerHeight}
	if contrast || cfg.Theme == 3 {
		v.Palette = Palette{0, 0x101010, 0xffffff, 0xf0f0f0, 0x999999, 0xffe733, 0x273343, 0}
	}
	v.Clear(v.Border)
	v.Rect(1, 1, PickerWidth-2, PickerHeight-2, 0, v.Paper)
	tr := cfg.Tr
	v.text(p.Title, 22, 29, v.fitText(p.Title, 20, 300), true, v.Ink, 0)
	v.Line(346, 22, 359, 35, 2, v.Muted)
	v.Line(359, 22, 346, 35, 2, v.Muted)
	v.hit(332, 8, 42, 42, "close")
	if p.Mode == PickTemplate {
		v.pickTemplate(p)
	} else if p.Days() {
		v.pickDays(p)
	} else {
		v.pickTime(p)
	}
	if p.Error != "" {
		v.Rect(4, 370, 380, 39, 0, v.Paper)
		ink := 0xb3372e
		if dark || contrast || cfg.Theme == 3 {
			ink = 0xffb77f
		}
		v.text(p.Error, 194, 389, 14, true, ink, 1)
	}
	if p.Mode == PickTemplate {
		v.button(20, 414, 348, 43, tr("Отмена", "Cancel"), "cancel", false)
	} else {
		v.button(20, 414, 155, 43, tr("Отмена", "Cancel"), "cancel", false)
		apply := tr("Применить", "Apply")
		if p.Mode == PickCopy {
			apply = tr("Копировать", "Copy")
		}
		v.button(185, 414, 183, 43, apply, "apply", true)
	}
	for _, hit := range v.hits {
		if hit.Action == p.Focus {
			r := hit.Rect
			for x := r.Min.X; x < r.Max.X; x++ {
				for y := r.Max.Y - 2; y < r.Max.Y; y++ {
					c.SetRGBA(x, y, paint.Color(v.Accent))
				}
			}
		}
	}
	return c.RGBA, v.hits
}

func (v *panelView) pickTemplate(p Picker) {
	names, selected := ShiftChoices(v.Config, p.Source)
	spacing := 350. / float64(len(names))
	for i, name := range names {
		key := "template:" + strconv.Itoa(i)
		y := 56 + spacing*float64(i)
		cy := y + spacing/2 - 3
		bg, fg := v.BG, v.Ink
		if i == selected {
			bg, fg = v.Soft, v.Accent
		}
		if v.Hover == key || v.Focus == key {
			bg = paint.Mix(bg, v.Accent, .13)
		}
		v.Rect(20, y, 348, spacing-6, 11, bg)
		v.hit(20, y, 348, spacing-6, key)
		if i == selected {
			v.Dot(42, cy, 10, v.Accent)
			v.Line(37, cy, 41, cy+4, 2, v.On)
			v.Line(41, cy+4, 47, cy-4, 2, v.On)
		} else {
			v.Dot(42, cy, 9, v.Border)
			v.Dot(42, cy, 7, bg)
		}
		if i < len(Shifts) {
			v.text(name, 65, cy-1, v.fitText(name, 16, 176), true, fg, 0)
			w := core.Shift{From: Shifts[i][0], To: Shifts[i][1]}
			a, b := w.Span()
			v.Rect(250, cy-4, 102, 8, 4, v.Border)
			v.daySpan(250, cy-4, 102, 8, a, b, v.Accent)
		} else {
			v.text(name, 65, cy-1, v.fitText(name, 16, 260), true, fg, 0)
			if i == len(Shifts) {
				v.Line(340, cy-5, 345, cy, 2, v.Accent)
				v.Line(345, cy, 340, cy+5, 2, v.Accent)
			}
		}
	}
}

func (v *panelView) pickTime(p Picker) {
	tr := v.Config.Tr
	if p.Pair() {
		for i, label := range []string{tr("Начало", "Start"), tr("Окончание", "End")} {
			x := 20 + float64(i)*179
			key := "side:" + strconv.Itoa(i)
			bg, fg := v.BG, v.Muted
			if p.Side == i {
				bg, fg = v.Soft, v.Accent
			}
			v.Rect(x, 58, 169, 49, 12, bg)
			v.text(label, x+12, 82, 14, true, fg, 0)
			v.text(TimeOfDay(p.Value[i]), x+156, 81, 21, true, fg, 2)
			v.hit(x, 58, 169, 49, key)
		}
	} else {
		v.Rect(20, 58, 348, 49, 12, v.Soft)
		v.text(TimeOfDay(p.Value[0]), 194, 81, 28, true, v.Accent, 1)
	}
	v.Rect(20, 207, 348, 42, 10, v.Soft)
	v.Dot(194, 223, 2.2, v.Accent)
	v.Dot(194, 234, 2.2, v.Accent)
	for col, label := range []string{tr("Часы", "Hours"), tr("Минуты", "Minutes")} {
		x := 20 + float64(col)*184
		fg := v.Muted
		if p.Column == col {
			fg = v.Accent
			v.Rect(x+69, 142, 26, 3, 1.5, fg)
		}
		v.text(label, x+82, 126, 14, true, fg, 1)
		for j := -2; j <= 2; j++ {
			cy := 228 + float64(j)*33
			delta := j
			if col == 1 {
				delta *= p.Step()
			}
			value := p.offset(col, delta)
			val := value / 60
			if col == 1 {
				val = value % 60
			}
			key := []string{"hour:", "minute:"}[col] + strconv.Itoa(j)
			color, size := v.Muted, 17.
			if j == 0 {
				color, size = v.Accent, 27
			} else if v.Hover == key {
				color = v.Accent
				v.Rect(x+18, cy-13, 128, 26, 8, v.BG)
			}
			if col == 1 && p.Mode == PickDuration && p.Value[p.Side] == p.Maximum && p.Maximum%60 == 0 && j != 0 {
				continue
			}
			v.text(fmt.Sprintf("%02d", val), x+82, cy-1, size, j == 0, color, 1)
			v.hit(x, cy-16, 164, 32, key)
		}
	}
	for i, step := range []int{1, 5} {
		x := 20 + float64(i)*87
		key := "step:" + strconv.Itoa(step)
		col, bg := v.Muted, v.BG
		if step == p.Step() {
			col, bg = v.Accent, v.Soft
		}
		v.Rect(x, 323, 80, 39, 9, bg)
		v.text(strconv.Itoa(step)+tr(" мин", " min"), x+40, 342, 14, true, col, 1)
		v.hit(x, 323, 80, 39, key)
	}
	v.button(199, 323, 169, 39, tr("Ввести вручную", "Type time"), "manual", false)
	hint := tr("Колесо мыши или стрелки для выбора", "Use the mouse wheel or arrow keys")
	if p.Mode == PickShift {
		if p.Value[1] < p.Value[0] {
			hint = tr("Окончание на следующий день", "Ends on the next day")
		} else if p.Value[0] == p.Value[1] {
			hint = tr("Круглосуточно", "All day")
		}
	}
	if p.Mode == PickLunch {
		hint = tr("Смена", "Shift") + "   " + TimeOfDay(p.Shift.From) + " – " + TimeOfDay(p.Shift.To)
	}
	if p.Mode == PickDuration && p.Minimum == 0 {
		hint = tr("00:00 отключает лимит", "00:00 turns the limit off")
	}
	v.text(hint, 194, 388, 13, false, v.Muted, 1)
}

func (v *panelView) pickDays(p Picker) {
	tr := v.Config.Tr
	for i, k := range []int{31, 96, 127} {
		key := "mask:" + strconv.Itoa(k)
		v.button(20+119*float64(i), 60, 110, 39, []string{tr("Пн – Пт", "Mon – Fri"), tr("Сб – Вс", "Sat – Sun"), tr("Все дни", "All days")}[i], key, false)
	}
	names := strings.Split(tr("Понедельник|Вторник|Среда|Четверг|Пятница|Суббота|Воскресенье", "Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday"), "|")
	for i, name := range names {
		y := 110 + float64(i)*37
		key := "mark:" + strconv.Itoa(i+1)
		ink := v.Ink
		if p.Source == i+1 {
			ink = v.Muted
		} else {
			v.hit(20, y, 348, 36, key)
			if v.Hover == key {
				v.Rect(20, y, 348, 36, 8, v.BG)
			}
		}
		v.text(name, 32, y+17, 15, true, ink, 0)
		w := v.Config.ShiftFor(i + 1)
		v.text(TimeOfDay(w.From)+" – "+TimeOfDay(w.To), 300, y+17, 14, false, v.Muted, 2)
		if p.Source == i+1 {
			v.text("—", 344, y+17, 16, false, v.Muted, 1)
			continue
		}
		if p.Mask&(1<<i) != 0 {
			v.Rect(332, y+6, 23, 23, 7, v.Accent)
			v.Line(337, y+17, 342, y+22, 2.5, v.On)
			v.Line(342, y+22, 350, y+12, 2.5, v.On)
		} else {
			v.Rect(332, y+6, 23, 23, 7, v.Border)
			v.Rect(334, y+8, 19, 19, 6, v.Paper)
		}
	}
	hint := tr("Отметьте дни начала смены", "Select the days when shifts start")
	if p.Mode == PickCopy {
		hint = tr("Копируются часы и обед, без смены выходных", "Copies hours and lunch, keeps days off")
	}
	v.text(hint, 194, 388, 13, false, v.Muted, 1)
}
