package desktop

import (
	"image"
	"lookawaygo/internal/ui"
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

type pickerWindow struct {
	ui.Picker
	h              uintptr
	owner          *app
	buffer         *dib
	hits           []ui.Hit
	pressed        string
	done, accepted bool
	wheel          int
}

func (a *app) pick(p ui.Picker) (ui.Picker, bool) {
	if a.picker != nil {
		return p, false
	}
	a.modal++
	defer func() { a.modal-- }()
	mon := user("MonitorFromWindow", a.h, 2)
	if user("IsWindowVisible", a.h) == 0 || a.running != nil {
		mon = user("MonitorFromPoint", packedPoint(cursor()), 2)
	}
	sc := monitor(mon)
	scale := min(sc.Scale()*float64(a.Config.Scale)/100, float64(sc.Work.Dx())/(ui.PickerWidth+20), float64(sc.Work.Dy())/(ui.PickerHeight+20))
	r := ui.Center(sc.Work, int(ui.PickerWidth*scale), int(ui.PickerHeight*scale))
	// Center over the triggering panel when possible, including on monitors
	// whose desktop coordinates are negative.
	if user("IsWindowVisible", a.h) != 0 && a.running == nil {
		var owner rect
		user("GetWindowRect", a.h, uintptr(unsafe.Pointer(&owner)))
		box := owner.image()
		left := max(sc.Work.Min.X, min(sc.Work.Max.X-r.Dx(), box.Min.X+(box.Dx()-r.Dx())/2))
		top := max(sc.Work.Min.Y, min(sc.Work.Max.Y-r.Dy(), box.Min.Y+(box.Dy()-r.Dy())/2))
		r = r.Add(image.Pt(left, top).Sub(r.Min))
	}
	h := user("CreateWindowExW", 0x88, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf(p.Title))), 0x80000000, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), a.h, 0, instance, 0)
	if h == 0 {
		return p, false
	}
	d := &pickerWindow{Picker: p, h: h, owner: a, buffer: newDIB(r.Dx(), r.Dy())}
	if d.buffer == nil {
		user("DestroyWindow", h)
		return p, false
	}
	a.picker = d
	defer func() {
		if a.pickLoop == nil {
			user("EnableWindow", a.h, 1)
		}
		user("DestroyWindow", h)
		a.picker = nil
		d.buffer.close()
		if a.pickLoop == nil && user("IsWindowVisible", a.h) != 0 {
			user("SetForegroundWindow", a.h)
		}
	}()
	if a.pickLoop != nil {
		d.render()
		a.pickLoop(d)
	} else {
		user("EnableWindow", a.h, 0)
		user("ShowWindow", h, 5)
		user("SetForegroundWindow", h)
		user("SetFocus", h)
		var msg message
		for !d.done {
			code := int32(user("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
			if code <= 0 {
				if code == 0 {
					user("PostQuitMessage", msg.W)
				}
				break
			}
			user("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
			user("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
		}
	}
	return d.Picker, d.accepted
}
func packedPoint(p image.Point) uintptr { return uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32 }

func (d *pickerWindow) render() {
	a := d.owner
	im, hits := ui.PickerImage(a.fonts, a.Config, a.Dark, a.Contrast, d.Picker, d.buffer.w, d.buffer.h)
	d.hits = hits
	d.buffer.copy(im)
}
func (d *pickerWindow) changed() {
	user("InvalidateRect", d.h, 0, 0)
}
func (d *pickerWindow) act(k string) {
	a := d.owner
	if d.Mode == ui.PickTemplate && strings.HasPrefix(k, "template:") {
		items, _ := ui.ShiftChoices(a.Config, d.Source)
		if n, err := strconv.Atoi(strings.TrimPrefix(k, "template:")); err == nil && n >= 0 && n < len(items) {
			d.Selection, d.accepted, d.done = n, true, true
		}
		return
	}
	switch k {
	case "close", "cancel":
		d.done = true
	case "apply":
		d.Error = d.Validate(a.Config)
		if d.Error == "" {
			d.accepted, d.done = true, true
		}
	case "manual":
		d.Error = ""
		if d.Mode == ui.PickDuration {
			if n, ok := a.number(a.Config.Tr("Минуты", "Minutes"), d.Value[0], d.Minimum, d.Maximum); ok {
				d.Value[0] = n
				d.Fine = n%5 != 0
			}
		} else {
			label := d.Title
			if d.Pair() {
				label = []string{a.Config.Tr("Начало", "Start"), a.Config.Tr("Окончание", "End")}[d.Side]
			}
			if n, ok := a.askTime(label, d.Value[d.Side]); ok {
				d.Value[d.Side] = n
				d.Fine = n%5 != 0
			}
		}
	default:
		d.Select(k)
	}
	d.changed()
}

func (d *pickerWindow) key(w uintptr) {
	switch w {
	case 27:
		d.act("cancel")
	case 13, 32:
		if d.Focus != "" {
			d.act(d.Focus)
		} else if d.Mode == ui.PickTemplate {
			d.moveTemplate(0)
			d.act(d.Focus)
		} else {
			d.act("apply")
		}
	case 9:
		n := len(d.hits)
		if n == 0 {
			return
		}
		i := slices.IndexFunc(d.hits, func(h ui.Hit) bool { return h.Action == d.Focus })
		if user("GetKeyState", 16)&0x8000 != 0 {
			if i < 0 {
				i = 0
			}
			i = (i + n - 1) % n
		} else {
			i = (i + 1) % n
		}
		d.Focus = d.hits[i].Action
	case 37, 39:
		if d.Clock() {
			d.Focus = ""
			d.Column = 0
			if w == 39 {
				d.Column = 1
			}
		}
	case 38, 40, 33, 34:
		n := 1
		if w == 38 || w == 33 {
			n = -1
		}
		if d.Mode == ui.PickTemplate {
			d.moveTemplate(n)
		} else if d.Clock() {
			if w == 33 || w == 34 {
				n *= 5
			}
			d.Spin(d.Column, n)
		}
	case 77, 113:
		if d.Clock() {
			d.act("manual")
		}
	case 49, 50:
		if d.Pair() {
			d.Side = int(w - 49)
			d.Focus = ""
		}
	}
	d.changed()
}
func (d *pickerWindow) moveTemplate(delta int) {
	items, selected := ui.ShiftChoices(d.owner.Config, d.Source)
	if n, err := strconv.Atoi(strings.TrimPrefix(d.Focus, "template:")); err == nil {
		selected = n
	}
	d.Focus = "template:" + strconv.Itoa((selected+delta%len(items)+len(items))%len(items))
	d.changed()
}
func (d *pickerWindow) proc(msg, w, l uintptr, pos image.Point) uintptr {
	switch msg {
	case 0xf:
		d.render()
		drawPanel(d.h, d.buffer)
	case 0x14:
		return 1
	case 0x10:
		d.done = true
	case 0x100:
		d.key(w)
	case 0x201:
		d.pressed = ui.HitTest(d.hits, pos)
	case 0x202:
		k := ui.HitTest(d.hits, pos)
		if k != "" && d.pressed == k {
			d.Focus = ""
			d.act(k)
		}
		d.pressed = ""
	case 0x200:
		k := ui.HitTest(d.hits, pos)
		if k != "" {
			user("SetCursor", user("LoadCursorW", 0, 32649))
		}
		if k != d.Hover {
			d.Hover = k
			d.changed()
		}
	case 0x20a:
		if d.Days() {
			return 0
		}
		pt := point{int32(pos.X), int32(pos.Y)}
		user("ScreenToClient", d.h, uintptr(unsafe.Pointer(&pt)))
		col := d.Column
		if pt.X >= 0 && int(pt.X) < d.buffer.w {
			col = 0
			if int(pt.X) >= d.buffer.w/2 {
				col = 1
			}
		}
		if col != d.Column {
			d.wheel = 0
		}
		d.Column = col
		d.wheel += int(int16(w >> 16))
		if delta := d.wheel / 120; delta != 0 {
			d.wheel %= 120
			if d.Mode == ui.PickTemplate {
				d.moveTemplate(-delta)
			} else {
				d.Spin(col, -delta)
				d.changed()
			}
		}
	case 0x7e, 0x2e0:
		d.done = true
	default:
		return user("DefWindowProcW", d.h, msg, w, l)
	}
	return 0
}

func (a *app) pickTime(title string, value int) (int, bool) {
	p, ok := a.pick(ui.Picker{Title: title, Mode: ui.PickTime, Value: [2]int{value}, Fine: value%5 != 0})
	return p.Value[0], ok
}
func (a *app) pickDuration(title string, value, low, high int) (int, bool) {
	p, ok := a.pick(ui.Picker{Title: title, Mode: ui.PickDuration, Value: [2]int{value}, Minimum: low, Maximum: high, Column: 1, Fine: value%5 != 0})
	return p.Value[0], ok
}

func (a *app) editHours(key string) {
	s := a.Config.Clone()
	tr := s.Tr
	day := a.WorkDay
	if strings.HasPrefix(key, "day") && key != "days" {
		if i, err := strconv.Atoi(key[3:]); err == nil && i >= 0 && i <= 7 {
			a.WorkDay = i
			a.Focus = ""
		}
		return
	}
	shift := s.ShiftFor(day)
	switch key {
	case "hours":
		s.Hours = !s.Hours
	case "workday":
		if day == 0 {
			return
		}
		s.Days ^= 1 << (day - 1)
		if s.Days == 0 {
			a.Note = tr("Выберите хотя бы один день", "Select at least one day")
			return
		}
	case "days", "copyshift":
		p := ui.Picker{Mode: ui.PickDays, Mask: s.Days, Title: tr("Рабочие дни", "Workdays")}
		if key == "copyshift" {
			p.Mode, p.Mask, p.Source = ui.PickCopy, 0, day
			p.Title = tr("Копировать график", "Copy schedule")
		}
		result, ok := a.pick(p)
		if !ok {
			return
		}
		if key == "days" {
			s.Days = result.Mask
		} else {
			s.CopyShift(day, result.Mask)
		}
	case "template", "systemtemplate", "from", "to", "lunchfrom", "lunchto", "lunch":
		if key == "template" || key == "systemtemplate" {
			items, selected := ui.ShiftChoices(s, day)
			i := -1
			if key == "systemtemplate" {
				// Keep the Windows system menu available to screen readers via F6.
				i = a.popup(items, selected)
			} else {
				p, ok := a.pick(ui.Picker{Mode: ui.PickTemplate, Source: day, Title: tr("Выбрать график", "Choose schedule")})
				if ok {
					i = p.Selection
				}
			}
			if i < 0 {
				return
			}
			if i == len(ui.Shifts)+1 {
				delete(s.Week, day)
				a.save(s)
				return
			}
			if i < len(ui.Shifts) {
				shift.From, shift.To = ui.Shifts[i][0], ui.Shifts[i][1]
			} else {
				key = "from"
			}
		}
		if key == "lunch" && shift.Lunch {
			shift.Lunch = false
		} else if key == "lunch" || key == "lunchfrom" || key == "lunchto" {
			shift = shift.WithLunch()
			if !shift.Lunch {
				a.Note = tr("Смена слишком короткая для обеда", "Shift too short for lunch")
				return
			}
			p := ui.Picker{Title: tr("Обеденный перерыв", "Lunch break"), Mode: ui.PickLunch, Shift: shift, Value: [2]int{shift.LunchFrom, shift.LunchTo}}
			if key == "lunchto" {
				p.Side = 1
			}
			p.Fine = p.Value[p.Side]%5 != 0
			result, ok := a.pick(p)
			if !ok {
				return
			}
			shift.LunchFrom, shift.LunchTo = result.Value[0], result.Value[1]
		} else if key == "from" || key == "to" {
			p := ui.Picker{Title: tr("Время смены", "Shift hours"), Mode: ui.PickShift, Value: [2]int{shift.From, shift.To}}
			if key == "to" {
				p.Side = 1
			}
			p.Fine = p.Value[p.Side]%5 != 0
			result, ok := a.pick(p)
			if !ok {
				return
			}
			shift.From, shift.To = result.Value[0], result.Value[1]
		}
		if shift.Lunch && !shift.LunchFits() {
			shift = shift.WithLunch()
			a.Note = tr("Обед перенесён в середину смены", "Lunch moved to mid-shift")
			if !shift.Lunch {
				a.Note = tr("Смена слишком короткая для обеда", "Shift too short for lunch")
			}
		}
		s.SetShift(day, shift)
	case "limit":
		n, ok := a.pickDuration(tr("Лимит дня", "Daily limit"), s.Limit, 0, 1440)
		if !ok {
			return
		}
		s.Limit = n
	case "mastertoday", "busy":
		a.action(key)
		return
	default:
		return
	}
	a.save(s)
}
