package desktop

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/media"
	"lookawaygo/internal/ui"
)

func (a *app) path(name string) string { return filepath.Join(filepath.Dir(a.configPath), name) }
func (a *app) save(s core.Settings) bool {
	if err := s.Validate(); err != nil {
		a.fail(err)
		return false
	}
	if err := core.Save(a.configPath, s); err != nil {
		a.fail(err)
		return false
	}
	now := time.Now()
	old := a.Config
	a.Config = s
	if a.Selected >= s.N() {
		a.Selected = 0
		if a.Page == "timers" {
			a.Section = 0
		}
	}
	if a.Offset*5 >= int(s.N()) {
		a.Offset = 0
	}
	if old.Limit != s.Limit {
		a.limit.Acknowledged = false
		a.limit.Later = time.Time{}
	}
	if r := a.running; r != nil {
		k := r.k
		cancel := !s.InHours(now) || s.Muted(now)
		switch {
		case r.daily:
			// A daily notice borrows the walk card, not the walk timer.
			cancel = cancel || old.Limit != s.Limit
		case !s.Enabled(k, now), k > core.Walk && old.N() != s.N():
			cancel = true
		case r.warning:
			// A pending warning must not adopt a new (possibly hours away)
			// deadline. Advance will issue a fresh one at the right time.
			cancel = cancel || old.At(k).Interval() != s.At(k).Interval() ||
				k == core.Blink && old.NoticeBlink != s.NoticeBlink ||
				k != core.Blink && old.Warning != s.Warning
		}
		if cancel {
			a.cancel()
		} else if old.Reduced != s.Reduced || old.LoopScenes != s.LoopScenes || old.Quality != s.Quality || old.Graphics != s.Graphics {
			a.running.quality = s.Quality
			a.running.cadence = 0
			a.running.reduced = s.Reduced
			a.running.loop = s.LoopScenes
			a.running.advanceMotion(0)
			a.running.remaining = -1
			a.syncFrames()
		}
	}
	ref := now
	if a.plan.Paused() {
		ref = a.plan.PausedAt
	}
	for k := core.Kind(0); k < s.N(); k++ {
		if k >= old.N() || s.At(k).Interval() != old.At(k).Interval() || old.Enabled(k, now) != s.Enabled(k, now) || k > core.Walk && old.N() != s.N() {
			a.plan.Restart(k, ref, s)
		}
	}
	if old.Language() != s.Language() {
		a.Note = ""
		if r := a.running; r != nil && r.k <= core.Walk && r.text != "" {
			r.text, _ = s.Prompt(r.k, a.mix.Text[r.k])
		}
	}
	if old.Scale != s.Scale || old.Monitor != s.Monitor || old.DisplayNumber != s.DisplayNumber || old.Language() != s.Language() {
		a.reflow()
	}
	if old.Theme != s.Theme {
		a.refreshStyle()
	}
	if old.Stats && !s.Stats {
		a.persistStats()
	}
	a.Profile = ""
	a.tray(1)
	return true
}
func (a *app) action(key string) {
	if key == "" {
		return
	}
	a.Note = ""
	defer a.invalidate()
	s := a.Config.Clone()
	tr := s.Tr
	cmd, arg, _ := strings.Cut(key, ":")
	idx, _ := strconv.Atoi(arg)
	k := core.Kind(idx)
	now := time.Now()
	switch cmd {
	case "show":
		user("ShowWindow", a.h, 9)
		user("SetForegroundWindow", a.h)
	case "hide":
		user("ShowWindow", a.h, 0)
		a.surface.close()
		a.surface = nil
	case "quit":
		user("PostQuitMessage", 0)
	case "home", "eyes", "timers", "settings", "stats":
		a.Page = cmd
		a.Offset = 0
		a.Section = 0
		a.Editing = false
		a.Focus = ""
		a.Timers = false
	case "section":
		a.Section = idx
		a.Focus = ""
	case "prev":
		a.Offset = max(0, a.Offset-1)
	case "next":
		a.Offset = min(int(s.N()-1)/5, a.Offset+1)
	case "day":
		a.editHours("day" + arg)
	case "eyemode":
		if idx < core.Delicate || idx > core.Prominent {
			return
		}
		s.EyeMode = idx
		a.save(s)
	case "visual":
		if idx < 0 || idx > eyes.Minimal {
			return
		}
		s.Graphics = idx
		a.save(s)
	case "quality":
		if idx < 0 || idx > eyes.Ultra {
			return
		}
		s.Quality = idx
		a.save(s)
	case "viewmode":
		if idx < 0 || idx > 5 {
			return
		}
		if idx < 3 {
			s.FarView = idx
		} else {
			s.WalkView = idx - 3
		}
		a.save(s)
	case "period":
		a.Period = idx
	case "detail":
		if k >= 0 && k < s.N() {
			a.Page = "timers"
			a.Section = 1
			a.Selected = k
			a.Focus = ""
		}
	case "auto", "edit", "pick":
		s.Animation = ""
		if cmd == "edit" {
			a.Editing = !a.Editing
			s.Style = eyes.Auto
		} else if cmd == "auto" {
			s.Style = eyes.Auto
			a.Editing = false
		} else if a.Editing {
			if n := slices.Index(s.Excluded, arg); n >= 0 {
				s.Excluded = slices.Delete(s.Excluded, n, n+1)
			} else if len(s.Pool()) > 1 {
				s.Excluded = append(s.Excluded, arg)
			} else {
				a.Note = tr("Оставьте хотя бы одну пару", "Keep at least one pair")
				return
			}
		} else {
			s.Style = arg
		}
		a.save(s)
	case "master":
		s.Off = !s.Muted(now)
		s.OffUntil = ""
		a.save(s)
	case "mastertoday":
		if s.OffUntil > now.Format(time.DateOnly) {
			s.OffUntil = ""
		} else if !s.Off {
			s.OffUntil = core.Tomorrow(now)
		}
		a.save(s)
	case "today", "toggle":
		if k < 0 || k >= s.N() {
			return
		}
		t := s.At(k)
		if cmd == "today" {
			if t.Disabled {
				a.Note = tr("Сначала включите таймер", "Enable the timer first")
				return
			}
			if t.Muted(now) {
				t.Until = ""
			} else {
				t.Until = core.Tomorrow(now)
			}
		} else {
			t.Disabled = !t.Muted(now)
			t.Until = ""
		}
		a.save(s)
	case "newtimer":
		if s.N() >= core.MaxTimers {
			a.Note = tr("Добавлено 12 таймеров", "12 custom timers added")
			return
		}
		if name, ok := a.ask(tr("Название таймера", "Timer name"), "", false); ok && name != "" {
			s.Extra = append(s.Extra, core.Extra{Name: name, Timer: core.Timer{Minutes: 60, Seconds: 30}})
			if a.save(s) {
				a.action(fmt.Sprintf("detail:%d", s.N()-1))
			}
		}
	case "start", "demo", "preview", "play", "walk", "far":
		if cmd == "walk" {
			k = core.Walk
		}
		if cmd == "far" {
			k = core.Far
		}
		if cmd == "play" || cmd == "preview" {
			k = 0
		}
		if cmd != "play" {
			arg = ""
		}
		if k < 0 || k >= s.N() {
			return
		}
		demo := cmd == "play" || cmd == "demo" || cmd == "preview"
		if !demo && (!s.Enabled(k, now) || a.plan.Paused()) {
			a.Note = tr("Включите таймер или выберите пробу", "Enable the timer or use Test")
			return
		}
		a.start(k, arg, demo)
	case "later":
		a.finish(true)
	case "pause":
		if a.plan.Paused() {
			a.plan.Resume(now)
		} else {
			a.cancel()
			if arg == "" {
				idx = 15
			}
			a.plan.Pause(now, time.Duration(idx)*time.Minute)
		}
		a.Paused = a.plan.Paused()
		a.tray(1)
	case "busy":
		a.busy()
	case "profiles":
		a.profiles("profiles")
	case "clearstats":
		if a.confirm(tr("Очистить локальную статистику?", "Clear local statistics?")) {
			a.History = core.Stats{}
			a.streak = 0
			a.persistStats()
		}
	case "csv":
		a.exportStats()
	case "slide":
		a.editField(arg)
	case "inc":
		a.changeNumber(arg, 1, false)
	case "dec":
		a.changeNumber(arg, -1, false)
	case "quick":
		a.changeNumber("interval", idx, true)
	case "resettime":
		a.resetTiming()
	case "opt":
		a.editField(arg)
	case "help":
		a.help()
	case "access":
		a.accessible()
	}
}
func (a *app) editField(key string) {
	if a.Page == "settings" && a.Section == ui.HoursSection {
		a.editHours(key)
		return
	}
	s := a.Config.Clone()
	tr := s.Tr
	if key == "stats" {
		s.Stats = !s.Stats
		a.save(s)
		return
	}
	var field ui.Field
	for _, f := range a.Fields(&s) {
		if f.Key == key {
			field = f
			break
		}
	}
	if field.Key == "" {
		return
	}
	if key == "startup" {
		if err := changeStart(!a.Startup); err != nil {
			a.fail(err)
		}
		a.Startup = autoStart()
		return
	}
	if field.Flag != nil {
		*field.Flag = !*field.Flag
		a.save(s)
		return
	}
	if field.Num != nil {
		if len(field.Choices) > 0 {
			i := a.popup(field.Choices, *field.Num)
			if i < 0 {
				return
			}
			*field.Num = i
			if key == "monitor" {
				s.Monitor = i
				s.DisplayNumber = 0
				if i >= 3 && i-3 < len(a.Displays) {
					s.DisplayNumber = a.Displays[i-3].Number
				}
			}
			if key == "position" && i == 11 {
				x, ok := a.number("X %", s.X, 0, 100)
				if !ok {
					return
				}
				y, ok := a.number("Y %", s.Y, 0, 100)
				if !ok {
					return
				}
				s.X, s.Y = x, y
			}
			if key == "melody" && i == 4 && s.CustomSound == "" {
				a.editField("wav")
				return
			}
		} else {
			label := field.Title
			if unit := strings.TrimSpace(field.Unit()); unit != "" {
				label += ", " + unit
			}
			var n int
			var ok bool
			if key == "snooze" {
				n, ok = a.pickDuration(field.Title, *field.Num, field.Low, field.High)
			} else {
				n, ok = a.number(label, *field.Num, field.Low, field.High)
			}
			if !ok {
				return
			}
			a.setNumber(&s, field, n)
		}
		a.save(s)
		return
	}
	switch key {
	case "intensity":
		i := a.popup(ui.IntensityNames(s), s.Intensity())
		if i < 0 {
			return
		}
		s.SetIntensity(i)
	case "sizing":
		i := a.popup(ui.SizeNames(s), ui.SizeIndex(s))
		switch i {
		case 0:
			s.WidthPercent = 75
		case 1, 2, 3, 4:
			s.WidthPercent = 0
			s.Size = ui.Widths[i-1]
		case 5:
			s.WidthPercent = 90
		case 6:
			n, ok := a.number(tr("Ширина экрана, %", "Display width, %"), max(15, s.WidthPercent), 15, 90)
			if !ok {
				return
			}
			s.WidthPercent = n
		case 7:
			n, ok := a.number(tr("Ширина, px", "Width, px"), s.Size, 120, 3840)
			if !ok {
				return
			}
			s.Size = n
			s.WidthPercent = 0
		default:
			return
		}
	case "delays":
		raw, ok := a.ask(tr("Минуты через пробел", "Minutes separated by spaces"), strings.Trim(fmt.Sprint(s.Quick), "[]"), false)
		if !ok {
			return
		}
		s.Quick = nil
		for _, v := range strings.Fields(strings.NewReplacer(",", " ", ";", " ").Replace(raw)) {
			n, _ := strconv.Atoi(v)
			s.Quick = append(s.Quick, n)
		}
	case "visibility":
		a.Section = ui.VisibilitySection
		a.Focus = ""
		return
	case "nighthours":
		d, ok := a.pick(ui.Picker{Mode: ui.PickShift, Title: field.Title, Value: [2]int{s.NightFrom, s.NightTo}, Fine: s.NightFrom%5 != 0})
		if !ok {
			return
		}
		s.NightFrom, s.NightTo = d.Value[0], d.Value[1]
	case "testfar":
		a.action("demo:1")
		return
	case "testwalk":
		a.action("demo:2")
		return
	case "identify":
		a.identifyDisplays(true)
		return
	case "lang":
		i := a.popup(core.Languages[:], s.Language())
		if i < 0 {
			return
		}
		s.SetLanguage(i)
	case "accessible":
		a.accessible()
		return
	case "help", "version", "author", "brand", "date":
		a.help()
		return
	case "folder":
		a.openFolder()
		return
	case "quit":
		a.action("quit")
		return
	case "rename", "name":
		name := s.Name
		if key == "rename" {
			name = s.Extra[a.Selected-3].Name
		}
		value, ok := a.ask(field.Title, name, false)
		if !ok {
			return
		}
		if key == "rename" {
			s.Extra[a.Selected-3].Name = value
		} else {
			s.Name = value
		}
	case "delete":
		if a.Selected > 2 && a.confirm(tr("Удалить этот таймер?", "Delete this timer?")) {
			s.Extra = slices.Delete(s.Extra, int(a.Selected)-3, int(a.Selected)-2)
			if a.save(s) {
				a.action("timers")
			}
		}
		return
	case "test":
		a.action(fmt.Sprintf("demo:%d", a.Selected))
		return
	case "preview", "mastertoday", "busy":
		a.action(key)
		return

	case "newrule", "rule", "calls":
		if key == "calls" {
			for _, name := range []string{"ms-teams.exe", "teams.exe", "zoom.exe", "webex.exe"} {
				if !slices.ContainsFunc(s.Rules, func(r core.Rule) bool { return strings.EqualFold(r.App, name) }) {
					s.Rules = append(s.Rules, core.Rule{App: name, Policy: core.Hold})
				}
			}
		} else {
			index := -1
			var exe string
			if key == "rule" {
				var list []string
				for _, r := range s.Rules {
					list = append(list, r.App+"    ·    "+ui.Policies(s)[r.Policy])
				}
				if len(list) == 0 {
					a.action("opt:newrule")
					return
				}
				index = a.popup(list, -1)
				if index < 0 {
					return
				}
				exe = s.Rules[index].App
			} else {
				name, ok := a.ask(tr("Имя программы, например zoom.exe", "Process name, e.g. zoom.exe"), "", false)
				if !ok || name == "" {
					return
				}
				exe = strings.ToLower(filepath.Base(name))
				if !strings.HasSuffix(exe, ".exe") {
					exe += ".exe"
				}
				index = slices.IndexFunc(s.Rules, func(r core.Rule) bool { return strings.EqualFold(r.App, exe) })
			}
			opts := ui.Policies(s)
			sel := -1
			if index >= 0 {
				sel = s.Rules[index].Policy
				opts = append(opts, tr("Удалить правило", "Delete rule"))
			}
			i := a.popup(opts, sel)
			if i < 0 {
				return
			}
			if i == 5 {
				s.Rules = slices.Delete(s.Rules, index, index+1)
			} else if index >= 0 {
				s.Rules[index].Policy = i
			} else {
				s.Rules = append(s.Rules, core.Rule{App: exe, Policy: i})
			}
		}
	case "phrases0", "phrases1", "phrases2":
		k := key[len(key)-1] - '0'
		value, ok := a.ask(tr("По одной фразе на строку", "One prompt per line"), strings.Join(s.Phrases[k], "\n"), true)
		if !ok {
			return
		}
		s.Phrases[k] = nil
		for _, line := range strings.Split(value, "\n") {
			x := strings.TrimSpace(line)
			if x != "" && !slices.Contains(s.Phrases[k], x) {
				s.Phrases[k] = append(s.Phrases[k], x)
			}
		}
	case "animation":
		i := a.popup([]string{"GIF / WebP / PNG", tr("Серия PNG из папки", "PNG sequence from folder"), tr("Вернуть встроенные", "Use built-in styles")}, -1)
		if i < 0 {
			return
		}
		if i == 2 {
			s.Animation = ""
		} else {
			filter := "*.gif;*.png;*.webp"
			if i == 1 {
				filter = "*.png"
			}
			path := a.file(field.Title, filter, "", "")
			if path == "" {
				return
			}
			if i == 1 {
				path = filepath.Dir(path)
			}
			if _, err := media.Load(path); err != nil {
				a.fail(err)
				return
			}
			s.Animation = path
		}
	case "wav":
		p := a.file(field.Title, "*.wav", "", "wav")
		if p == "" {
			return
		}
		if _, err := media.Wave(p, 100); err != nil {
			a.fail(err)
			return
		}
		s.CustomSound = p
		s.Melody = 4
	case "listen":
		a.play(false, true)
		return
	case "profiles", "delprofile", "saveprofile":
		a.profiles(key)
		return
	case "export":
		path := a.file(field.Title, "*.json", "LookAwayGo-settings.json", "json")
		if path != "" {
			a.fail(core.Save(path, s.Shared()))
		}
		return
	case "import":
		path := a.file(field.Title, "*.json", "", "json")
		if path == "" {
			return
		}
		fresh := core.Defaults()
		if err := core.Read(path, &fresh); err != nil {
			a.fail(err)
			return
		}
		if err := fresh.Validate(); err != nil {
			a.fail(err)
			return
		}
		if !a.confirm(tr("Заменить текущие настройки?", "Replace current settings?")) {
			return
		}
		fresh = fresh.Shared()
		fresh.Stats = s.Stats
		fresh.Name = s.Name
		s = fresh
	case "resetall":
		if !a.confirm(tr("Вернуть исходные настройки приложения?", "Reset app settings?")) {
			return
		}
		s = core.Defaults()
		s.SetLanguage(a.Config.Language())
	default:
		return
	}
	a.save(s)
}

func (a *app) askTime(title string, minute int) (int, bool) {
	raw, ok := a.ask(title+"  (HH:MM)", ui.TimeOfDay(minute), false)
	if !ok {
		return 0, false
	}
	t, err := time.Parse("15:04", raw)
	if err != nil {
		a.message("LookAwayGo", a.Config.Tr("Введите время в формате ЧЧ:ММ", "Enter time as HH:MM"), 0x30)
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}
func (a *app) busy() {
	tr := a.Config.Tr
	labels := []string{tr("15 минут", "15 minutes"), tr("30 минут", "30 minutes"), tr("1 час", "1 hour"), tr("До времени…", "Until time…"), tr("До завтра", "Until tomorrow"), tr("До возобновления или перезапуска", "Until resumed or restarted"), tr("Своё время в минутах…", "Custom minutes…")}
	if a.plan.Paused() {
		labels = append(labels, tr("Возобновить", "Resume"))
	}
	i := a.popup(labels, -1)
	if i < 0 {
		return
	}
	now := time.Now()
	var d time.Duration
	switch i {
	case 0, 1, 2:
		d = time.Duration([]int{15, 30, 60}[i]) * time.Minute
	case 3, 4:
		m := 0
		if i == 3 {
			n, ok := a.pickTime(labels[3], (now.Hour()*60+now.Minute()+30)%1440)
			if !ok {
				return
			}
			m = n
			now = time.Now()
		}
		t := time.Date(now.Year(), now.Month(), now.Day(), m/60, m%60, 0, 0, now.Location())
		if !t.After(now) {
			t = t.AddDate(0, 0, 1)
		}
		d = t.Sub(now)
	case 6:
		n, ok := a.pickDuration(tr("Режим «Занят»", "Busy mode"), 45, 1, 1440)
		if !ok {
			return
		}
		d = time.Duration(n) * time.Minute
		now = time.Now()
	case 7:
		a.action("pause")
		return
	}
	a.cancel()
	a.plan.Pause(now, d)
	a.Paused = true
	a.tray(1)
}
func (a *app) profiles(cmd string) {
	tr := a.Config.Tr
	profiles := map[string]core.Settings{}
	path := a.path("profiles.json")
	if err := core.Read(path, &profiles); err != nil {
		a.fail(err)
		return
	}
	if profiles == nil {
		profiles = map[string]core.Settings{}
	}
	var names []string
	for name := range profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	switch cmd {
	case "saveprofile":
		name, ok := a.ask(tr("Название профиля", "Profile name"), a.Profile, false)
		if !ok || name == "" {
			return
		}
		if _, exists := profiles[name]; exists && !a.confirm(tr("Заменить профиль?", "Replace profile?")) {
			return
		}
		profiles[name] = a.Config.ProfileCopy()
		a.Profile = name
	case "delprofile":
		if len(names) == 0 {
			a.Note = tr("Нет сохранённых профилей", "No saved profiles")
			return
		}
		i := a.popup(names, -1)
		if i < 0 || !a.confirm(tr("Удалить профиль?", "Delete profile?")) {
			return
		}
		delete(profiles, names[i])
		if a.Profile == names[i] {
			a.Profile = ""
		}
	default:
		choices := append([]string{tr("Рабочий день", "Work day"), tr("Интенсивная работа", "Deep work"), tr("Кино и встречи", "Movies and meetings"), tr("Выходной", "Weekend")}, names...)
		i := a.popup(choices, -1)
		if i < 0 {
			return
		}
		var s core.Settings
		if i < 4 {
			s = a.Config.Preset(i)
		} else {
			s = profiles[choices[i]]
		}
		// A change of profile should never silently lift a temporary opt-out.
		s.OffUntil = a.Config.OffUntil
		s.Off = a.Config.Off
		s.Stats = a.Config.Stats
		for n := range 3 {
			s.Timers[n].Until = a.Config.Timers[n].Until
			s.Timers[n].Disabled = a.Config.Timers[n].Disabled
		}
		if a.save(s) {
			a.Profile = choices[i]
		}
		return
	}
	a.fail(core.Save(path, profiles))
}
func (a *app) exportStats() {
	path := a.file("CSV", "*.csv", "LookAwayGo.csv", "csv")
	if path == "" {
		return
	}
	f, err := os.Create(path)
	if err != nil {
		a.fail(err)
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write(strings.Fields("date work_seconds rest_seconds longest_seconds blink far walk extra deferred skipped"))
	var days []string
	for day := range a.History {
		days = append(days, day)
	}
	sort.Strings(days)
	for _, day := range days {
		d := a.History[day]
		r := []string{day}
		for _, n := range []int{d.Work, d.Rest, d.Longest, d.Completed[0], d.Completed[1], d.Completed[2], d.Completed[3], d.Deferred, d.Skipped} {
			r = append(r, strconv.Itoa(n))
		}
		w.Write(r)
	}
	w.Flush()
	a.fail(w.Error())
}
func (a *app) help() {
	tr := a.Config.Tr
	a.message("LookAwayGo  "+core.Version, tr("Tab и стрелки — выбор, Enter — действие.\nF6 — системное меню элементов.\nCtrl+Alt+Пробел — отложить.\nEsc в окне настроек — закрыть пробу или отложить.\nCtrl+Shift+Alt+Esc 3 секунды — аварийный выход из перерыва.", "Tab or arrows to move, Enter to select.\nF6 opens the native controls menu.\nCtrl+Alt+Space snoozes.\nEsc in settings dismisses a preview or snoozes.\nHold Ctrl+Shift+Alt+Esc for 3 seconds to exit a break.")+"\n\nKovaLAB • Tech   /   Koval Andrey Borisovich", 0x40)
}
func (a *app) accessible() {
	tr := a.Config.Tr
	actions := []string{"home", "eyes", "timers", "settings", "stats", "busy", "hide", "quit"}
	names := []string{tr("Обзор", "Home"), tr("Глаза", "Eyes"), tr("Таймеры", "Timers"), tr("Настройки", "Settings"), tr("Статистика", "Statistics"), tr("Пауза", "Pause"), tr("В трей", "Hide"), tr("Выход", "Exit")}
	add := func(action, label string) { actions = append(actions, action); names = append(names, label) }
	s := a.Config
	if a.Page == "settings" {
		for i, name := range ui.Sections(s) {
			add("section:"+strconv.Itoa(i), name)
		}
	}
	if a.Page == "settings" || a.Page == "timers" && a.Section == 1 {
		for _, f := range a.Fields(&s) {
			key := f.Key
			if a.Section == ui.HoursSection && key == "template" {
				key = "systemtemplate"
			}
			add("opt:"+key, f.Title+"   "+f.Value)
		}
	} else if a.Page == "eyes" {
		add("auto", tr("Автоматически", "Automatic"))
		add("preview", tr("Предпросмотр", "Preview"))
		for _, e := range eyes.Catalog {
			add("pick:"+e.ID, ui.EyeName(s, e))
		}
	} else {
		for k := core.Kind(0); k < s.N(); k++ {
			id := strconv.Itoa(int(k))
			name := s.Label(k)
			add("detail:"+id, name+tr(" • изменить", " • edit"))
			add("toggle:"+id, name+tr(" • вкл./выкл.", " • toggle"))
			add("today:"+id, name+tr(" • до завтра", " • until tomorrow"))
		}
	}
	if i := a.popup(names, -1); i >= 0 {
		a.action(actions[i])
	}
}
