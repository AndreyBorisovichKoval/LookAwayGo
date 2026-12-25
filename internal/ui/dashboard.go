package ui

import (
	"fmt"
	"strconv"
	"time"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
)

func trim(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:max(n-1, 0)]) + "…"
}
func (v *panelView) check(x, y float64, on bool, key string) {
	col := v.Border
	if v.Hover == key {
		col = v.Accent
	}
	v.Rect(x, y, 25, 25, 7, col)
	v.Rect(x+2, y+2, 21, 21, 6, v.Paper)
	if on {
		v.Rect(x, y, 25, 25, 7, v.Accent)
		v.Line(x+6, y+12, x+11, y+17, 2.6, v.On)
		v.Line(x+11, y+17, x+19, y+8, 2.6, v.On)
	}
	v.hit(x-7, y-7, 39, 39, key)
}
func (v *panelView) heading(title, hint string) {
	v.text(title, 32, 119, 30, true, v.Ink, 0)
	v.text(hint, 33, 158, v.fitText(hint, 15, v.w-66), false, v.Muted, 0)
}
func (v *panelView) master() {
	tr := v.Config.Tr
	text := tr("Отключить всё", "Disable all")
	if v.Config.Muted(v.Now) {
		text = tr("Включить всё", "Enable all")
	}
	v.button(v.w-195, 100, 163, 40, text, "master", v.Config.Muted(v.Now))
}
func (v *panelView) overview() {
	s := v.Config
	tr := s.Tr
	status := tr("Отвернись от экрана и иди", "Look away and take a walk")
	if v.Paused {
		status = tr("Пауза до возобновления", "Paused until you resume")
		if !v.Plan.ResumeAt.IsZero() {
			status = tr("Пауза до ", "Paused until ") + v.Plan.ResumeAt.Format("15:04")
		}
	}
	if v.Running != "" {
		status = v.Running
	}
	if s.Muted(v.Now) {
		status = tr("Все напоминания выключены", "All reminders are off")
	}
	v.heading(tr("План на сегодня", "Today"), status)
	v.master()
	for i := range 3 {
		k := core.Kind(i)
		key := strconv.Itoa(i)
		y := 191 + float64(i)*143
		t := s.Timers[i]
		v.Rect(32, y, v.w-64, 129, 19, v.Paper)
		tint := []int{0xcdf7ea, 0xe0e9ff, 0xffe7cd}[i]
		if v.Dark {
			tint = []int{0x9edaca, 0xabc4f5, 0xf1caa6}[i]
		}
		v.Rect(47, y+15, 105, 99, 15, tint)
		c := v.Local(99, y+64, 1, 1)
		switch k {
		case core.Blink:
			eyes.Draw(c, "lagoon", 0, 0, 90, eyes.Pose{Open: 1})
		case core.Far:
			c.Dot(13, -12, 13, 0xffae35)
			c.Fill(paint.M(-40, 18).Q(-23, -35, 3, 0).L(22, 19), 0x506abf)
			c.Fill(paint.M(-22, 18).Q(17, -20, 39, 18), 0x244c87)
			c.Line(-29, 25, 27, 25, 3, 0x6483ca)
		case core.Walk:
			c.Fill(paint.M(-29, -12).L(-16, -28).Q(3, -8, 22, -6).Q(38, -4, 37, 13).L(-32, 13).Q(-38, 2, -29, -12), 0xcf5327)
			c.Line(-32, 19, 36, 19, 5, 0x703d39)
			c.Line(-4, -11, -10, -3, 3, 0xfff6ec)
			c.Line(6, -7, 1, 0, 3, 0xfff6ec)
		}
		x := 173.
		v.text(s.Label(k), x, y+34, v.fitText(s.Label(k), 20, v.w-x-360), true, v.Ink, 0)
		interval := tr("Раз в ", "Every ") + timerText(s, t)
		v.text(interval, x, y+65, v.fitText(interval, 15, v.w-x-352), false, v.Muted, 0)
		v.hit(46, y+12, 300, 75, "detail:"+key)
		ref := v.Now
		if v.Paused {
			ref = v.Plan.PausedAt
		}
		left := v.Plan.Due[i].Sub(ref)
		if v.Plan.Due[i].IsZero() {
			left = t.Interval()
		}
		clock := core.Clock(left)
		color := v.Accent
		if !s.Enabled(k, v.Now) {
			clock = tr("Выкл.", "Off")
			color = v.Muted
			if !t.Disabled && t.Muted(v.Now) {
				clock = tr("До завтра", "Tomorrow")
			}
		}
		v.text(clock, v.w-294, y+45, 23, true, color, 1)
		v.Rect(x, y+93, v.w-406, 6, 3, v.Border)
		if s.Enabled(k, v.Now) {
			progress := max(0, min(1, 1-float64(left)/float64(t.Interval())))
			if progress > 0 {
				v.Rect(x, y+93, (v.w-406)*progress, 6, 3, v.Accent)
			}
		}
		v.button(v.w-197, y+19, 145, 40, tr("Начать", "Start now"), "start:"+key, false)
		v.button(v.w-197, y+70, 145, 40, tr("Проверить", "Test"), "demo:"+key, false)
	}
	v.button(32, 631, 215, 40, tr("Настроить таймеры", "Edit timers"), "timers", false)
	v.button(v.w-280, 631, 248, 40, trim(tr("Профиль · ", "Profile · ")+v.profileName(), 23), "profiles", false)
}
func (v Panel) profileName() string {
	if v.Profile == "" {
		return v.Config.Tr("Текущий", "Current")
	}
	return v.Profile
}
func (v *panelView) timers() {
	s := v.Config
	tr := s.Tr
	if v.Section == 1 {
		k := v.Selected
		if k < 0 || k >= s.N() {
			k = 0
		}
		v.heading(trim(s.Label(k), 16), tr("Передвиньте ползунок или нажмите на число для точного ввода.", "Drag a slider or click a number for precise entry."))
		v.button(v.w-204, 99, 172, 41, tr("Все таймеры", "All timers"), "timers", false)
		v.timerControls(s, k)
		return
	}
	v.heading(tr("Таймеры", "Timers"), tr("Снимите галочку для полного отключения или выберите «До завтра».", "Uncheck to turn off, or pause just for today."))
	v.master()
	start := v.Offset * 5
	for i := start; i < min(start+5, int(s.N())); i++ {
		k := core.Kind(i)
		t := s.At(k)
		key := strconv.Itoa(i)
		y := 189 + float64(i-start)*83
		v.Rect(32, y, v.w-64, 73, 15, v.Paper)
		v.check(49, y+24, !t.Muted(v.Now), "toggle:"+key)
		v.text(trim(s.Label(k), 18), 92, y+23, 17, true, v.Ink, 0)
		v.text(timerText(s, *t), 92, y+48, 14, false, v.Muted, 0)
		v.hit(90, y+4, 180, 65, "detail:"+key)
		if !v.Portrait {
			v.text(Levels(s)[t.Level], v.w-490, y+36, 14, true, v.Muted, 1)
		}
		off := !t.Disabled && t.Muted(v.Now)
		label := tr("До завтра", "Until tomorrow")
		if off {
			label = tr("Вернуть", "Resume")
		}
		v.button(v.w-392, y+16, 125, 41, label, "today:"+key, off)
		v.button(v.w-256, y+16, 99, 41, tr("Проба", "Test"), "demo:"+key, false)
		v.button(v.w-146, y+16, 96, 41, tr("Изменить", "Edit"), "detail:"+key, false)
	}
	v.button(32, 619, 175, 42, tr("+  Новый таймер", "+  New timer"), "newtimer", false)
	v.button(219, 619, 155, 42, tr("Все до завтра", "All until tomorrow"), "mastertoday", s.OffUntil > v.Now.Format(time.DateOnly))
	if s.N() > 5 {
		v.button(v.w-204, 619, 45, 42, "‹", "prev", false)
		v.text(fmt.Sprintf("%d / %d", v.Offset+1, (s.N()+4)/5), v.w-119, 639, 15, true, v.Muted, 1)
		v.button(v.w-77, 619, 45, 42, "›", "next", false)
	}
}
func (v *panelView) stats() {
	s := v.Config
	tr := s.Tr
	labels := []string{tr("Сегодня", "Today"), tr("7 дней", "7 days"), tr("30 дней", "30 days"), tr("Год", "Year")}
	v.heading(tr("Статистика", "Statistics"), tr("Учитываются завершённые таймеры. Данные остаются на устройстве.", "Counts completed timers. Data stays on this device."))
	label := tr("Включить учёт", "Enable tracking")
	if s.Stats {
		label = tr("Учёт включён", "Tracking enabled")
	}
	v.button(v.w-215, 99, 183, 41, label, "opt:stats", s.Stats)
	w := (v.w - 100) / 4
	for i, l := range labels {
		v.button(32+float64(i)*(w+12), 188, w, 42, l, fmt.Sprintf("period:%d", i), i == v.Period)
	}
	d := v.History.Summary(v.Now, []int{1, 7, 30, 365}[v.Period])
	for i, label := range []string{tr("За компьютером", "Desk time"), tr("На перерывах", "Break time"), tr("Без прогулки", "Longest stretch")} {
		x := 32 + float64(i)*(v.w-52)/3
		v.Rect(x, 251, (v.w-88)/3, 110, 16, v.Paper)
		v.text(label, x+18, 280, v.fitText(label, 16, (v.w-88)/3-33), true, v.Muted, 0)
		v.text(core.Clock(time.Duration([]int{d.Work, d.Rest, d.Longest}[i])*time.Second), x+18, 322, 28, true, v.Accent, 0)
	}
	labels = []string{s.Label(0), s.Label(1), s.Label(2), tr("Другие", "Other"), tr("Отложено", "Deferred"), tr("Пропущено", "Skipped")}
	vals := []int{d.Completed[0], d.Completed[1], d.Completed[2], d.Completed[3], d.Deferred, d.Skipped}
	high := max(1, slicesMax(vals))
	for i, l := range labels {
		y := 390 + float64(i)*39
		v.text(l, 36, y, 16, true, v.Ink, 0)
		v.Rect(213, y-4, v.w-330, 9, 4, v.Border)
		if vals[i] > 0 {
			v.Rect(213, y-4, (v.w-330)*float64(vals[i])/float64(high), 9, 4, v.Accent)
		}
		v.text(strconv.Itoa(vals[i]), v.w-42, y, 16, true, v.Ink, 2)
	}
	v.button(32, 626, 181, 41, tr("Очистить историю", "Clear history"), "clearstats", false)
	v.button(v.w-214, 626, 182, 41, tr("Выгрузить CSV", "Export CSV"), "csv", false)
}
func slicesMax(vals []int) int {
	m := 0
	for _, v := range vals {
		m = max(m, v)
	}
	return m
}
