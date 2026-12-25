package main

import (
	"lookawaygo/internal/core"
	"lookawaygo/internal/ui"
	"time"
)

func weekPreviews(t *ui.Type) {
	cfg := core.Defaults()
	cfg.Hours = true
	cfg.Lunch = true
	cfg.SetShift(5, core.Shift{From: 480, To: 960, Lunch: true, LunchFrom: 720, LunchTo: 765})
	now := time.Date(2026, 12, 24, 10, 30, 0, 0, time.Local)
	p := ui.Panel{Config: cfg, Page: "settings", Section: ui.HoursSection, Now: now}
	render := func(name string) {
		w, h := ui.Dimensions(p.Portrait)
		im, _ := ui.PanelImage(t, p, w, h)
		write(name+".png", im)
	}
	render("docs/preview/week")
	pick := func(name string, d ui.Picker) {
		im, _ := ui.PickerImage(t, p.Config, p.Dark, false, d, 485, 593)
		write(name+".png", im)
	}
	pick("docs/preview/shifts", ui.Picker{Title: "Выбрать график", Mode: ui.PickTemplate})
	pick("docs/preview/clock", ui.Picker{Title: "Время смены", Mode: ui.PickShift, Value: [2]int{570, 1110}, Column: 1})
	p.Dark = true
	p.WorkDay = 4
	p.Config.SetShift(4, core.Shift{From: 1320, To: 360, Lunch: true, LunchFrom: 90, LunchTo: 135})
	render("docs/preview/night-shift")
	pick("docs/preview/copy-days", ui.Picker{Title: "Копировать график", Mode: ui.PickCopy, Source: 4, Mask: 5})
	p.Portrait = true
	render(".cache/week-short")
	p.Config.Tajik = true
	render(".cache/week-short-tg")
	pick(".cache/clock-tg", ui.Picker{Title: "Танаффуси нисфирӯзӣ", Mode: ui.PickLunch, Shift: p.Config.ShiftFor(4), Value: [2]int{90, 135}, Column: 1})
	p.Config.EN, p.Config.Tajik, p.Dark = true, false, false
	p.Config.Hours = false
	p.Config.Limit = 540
	p.WorkDay = 7
	render(".cache/week-short-en")
}
