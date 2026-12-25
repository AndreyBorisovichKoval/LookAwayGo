package ui

import (
	"fmt"
	"lookawaygo/internal/core"

	"path/filepath"
	"strconv"
	"strings"
)

// Fields drive both the rendered panel and native keyboard editing.
type Field struct {
	Key, Title, Value string
	Flag              *bool
	Num               *int
	Choices           []string
	Low, High         int
}

func Levels(s core.Settings) []string {
	return []string{s.Tr("Мягкий", "Soft"), s.Tr("Обычный", "Normal"), s.Tr("Строгий", "Strict"), s.Tr("Максимальный", "Maximum")}
}
func Policies(s core.Settings) []string {
	return []string{s.Tr("Как обычно", "Normal"), s.Tr("Мягко", "Gentle"), s.Tr("До выхода", "Defer"), s.Tr("Заморозить", "Freeze"), s.Tr("Только звук", "Sound only")}
}
func Sections(s core.Settings) []string {
	tr := s.Tr
	return []string{tr("Оформление", "Appearance"), tr("Анимация", "Animation"), tr("Перерывы", "Breaks"), tr("Расписание", "Schedule"), tr("Исключения", "Exceptions"), tr("Звуки", "Sound"), tr("Подсказки", "Prompts"), tr("Профили", "Profiles"), tr("О программе", "About"), tr("Сцены", "Scenes"), tr("Графика", "Graphics"), tr("Видимость", "Visibility")}
}
func TimeOfDay(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }
func DayNames(s core.Settings) []string {
	return strings.Fields(s.Tr("Пн Вт Ср Чт Пт Сб Вс", "Mo Tu We Th Fr Sa Su"))
}

func (p Panel) Fields(s *core.Settings) []Field {
	tr := s.Tr
	rows := []Field{}
	action := func(key, title, value string) { rows = append(rows, Field{Key: key, Title: title, Value: value}) }
	flag := func(key, title string, b *bool) {
		val := tr("Выкл.", "Off")
		if *b {
			val = tr("Вкл.", "On")
		}
		rows = append(rows, Field{Key: key, Title: title, Value: val, Flag: b})
	}
	num := func(key, title string, n *int, min, max int, unit string) {
		rows = append(rows, Field{Key: key, Title: title, Value: strconv.Itoa(*n) + unit, Num: n, Low: min, High: max})
	}
	choose := func(key, title string, n *int, choices ...string) {
		value := tr("Все экраны", "All displays")
		if *n >= 0 && *n < len(choices) {
			value = choices[*n]
		}
		rows = append(rows, Field{Key: key, Title: title, Value: value, Num: n, Choices: choices})
	}
	displayChoice := func() {
		count := p.MonitorCount
		if len(p.Displays) > 0 {
			count = len(p.Displays)
		}
		list := []string{fmt.Sprintf("%s (%d)", tr("Все экраны", "All displays"), count), tr("Активное окно", "Active window"), tr("Под курсором", "Under pointer")}
		for i := 0; i < count; i++ {
			name := fmt.Sprintf(tr("Экран %d", "Display %d"), i+1)
			if i < len(p.Displays) {
				sc := p.Displays[i]
				name += fmt.Sprintf(" · %d×%d", sc.Bounds.Dx(), sc.Bounds.Dy())
				if i == PrimaryIndex(p.Displays) {
					name += " ★"
				}
			}
			list = append(list, name)
		}
		index := s.Monitor
		if index >= 3 && len(p.Displays) > 0 {
			index = DisplayIndex(p.Displays, *s)
			if index >= 0 {
				index += 3
			}
		}
		choose("monitor", fmt.Sprintf("%s · %d", tr("Экраны напоминаний", "Reminder displays"), count), &index, list...)
		if index < 0 || index >= len(list) {
			rows[len(rows)-1].Value = tr("Отключён → основной", "Offline → primary")
		}
	}
	minutes := tr(" мин", " min")
	sec := tr(" с", " s")
	if p.Page == "timers" {
		k := p.Selected
		if k < 0 || k >= s.N() {
			k = 0
		}
		t := s.At(k)
		lim := core.Limits(k)
		if k == core.Blink {
			action("intensity", tr("Интенсивность", "Intensity"), IntensityNames(*s)[s.Intensity()])
			num("interval", tr("Напоминать каждые", "Remind every"), &t.EverySec, lim.Interval.Min, lim.Interval.Max, sec)
			lim.Duration.Max = min(lim.Duration.Max, t.EverySec-1)
		} else {
			num("interval", tr("Интервал", "Interval"), &t.Minutes, lim.Interval.Min, lim.Interval.Max, minutes)
		}
		num("duration", tr("Длительность", "Duration"), &t.Seconds, lim.Duration.Min, lim.Duration.Max, sec)

		if k == core.Far || k == core.Walk {
			mode := &s.FarView
			if k == core.Walk {
				mode = &s.WalkView
			}
			choose("view", tr("Вид напоминания", "Reminder view"), mode, SceneModes(*s)...)
		}
		choose("level", tr("Строгость", "Level"), &t.Level, Levels(*s)...)
		choose("counting", tr("Как считать время", "Time tracking"), &t.Counting, tr("Непрерывно", "Continuous"), tr("По активности", "Active only"), tr("Со сбросом", "Reset on idle"))
		if k == 0 {
			num("blinks", tr("Морганий за показ", "Blinks per reminder"), &s.Count, 1, 5, "")
			num("noticeblink", tr("Предупредить заранее", "Advance notice"), &s.NoticeBlink, 0, t.EverySec/2, sec)
		} else if k == core.Walk {
			flag("confirm", tr("Ждать «Я пошёл»", "Wait for confirmation"), &s.Confirm)
			flag("watch", tr("Пауза, если продолжаю работать", "Pause during input"), &s.Watch)
		} else if k > core.Walk {
			action("rename", tr("Название", "Title"), trim(s.Extra[k-3].Name, 18))
			action("delete", tr("Удалить таймер", "Remove timer"), tr("Удалить…", "Delete…"))
		}
		action("test", tr("Проба без изменения расписания", "Test without rescheduling"), tr("Запустить", "Start"))
		return rows
	}
	switch p.Section {
	case 0:
		action("lang", tr("Язык", "Language"), core.Languages[s.Language()])
		displayChoice()
		action("identify", tr("Определить экраны", "Identify displays"), tr("Показать номера", "Show numbers"))
		choose("theme", tr("Тема", "Theme"), &s.Theme, tr("Системная", "System"), tr("Светлая", "Light"), tr("Тёмная", "Dark"), tr("Контрастная", "High contrast"))
		num("scale", tr("Масштаб окна", "Window scale"), &s.Scale, 100, 200, "%")
		num("dim", tr("Затемнение экрана", "Screen dimming"), &s.Dim, 0, 95, "%")
		flag("reduced", tr("Меньше движения", "Reduced motion"), &s.Reduced)
		startup := p.Startup
		flag("startup", tr("Запуск с Windows", "Run at sign-in"), &startup)
		flag("stats", tr("Локальная статистика", "Local statistics"), &s.Stats)
		action("accessible", tr("Управление с клавиатуры", "Keyboard controls"), "F6")
	case 1:
		action("sizing", tr("Размер глаз", "Eye size"), sizeName(*s))
		if s.WidthPercent > 0 {
			num("width", tr("Ширина экрана", "Display width"), &s.WidthPercent, 15, 90, "%")
		} else {
			num("size", tr("Ширина глаз", "Eye width"), &s.Size, 120, 3840, " px")
		}

		opacity := strconv.Itoa(s.Alpha) + "%"
		if s.AutoOpacity {
			opacity = tr("Авто", "Automatic")
		}
		action("visibility", tr("Непрозрачность глаз", "Eye opacity"), EyeModes(*s)[s.EyeMode]+" · "+opacity+"  ›")
		num("speed", tr("Скорость моргания", "Blink speed"), &s.Speed, 50, 200, "%")
		choose("position", tr("Положение", "Position"), &s.Position, strings.Split(tr("Слева сверху|Сверху|Справа сверху|Слева|В центре|Справа|Слева снизу|Снизу|Справа снизу|У курсора|Случайно|Свои координаты", "Top left|Top|Top right|Left|Center|Right|Bottom left|Bottom|Bottom right|Near cursor|Random|Custom"), "|")...)
		displayChoice()
		flag("follow", tr("Взгляд за курсором", "Track pointer"), &s.Follow)
		flag("caption", tr("Подпись к глазам", "Blink caption"), &s.Caption)
		name := tr("Выбрать…", "Browse…")
		if s.Animation != "" {
			name = filepath.Base(s.Animation)
		}
		action("animation", tr("Своя анимация", "Custom animation"), name)
		action("preview", tr("В реальном размере", "Actual size"), tr("Показать", "Preview"))
	case 2:
		num("snooze", tr("Отсрочка по умолчанию", "Default snooze"), &s.Snooze, 1, 240, minutes)
		action("delays", tr("Варианты отсрочки", "Snooze choices"), strings.Trim(fmt.Sprint(s.Quick), "[]")+minutes)
		num("warning", tr("Предупреждение", "Advance notice"), &s.Warning, 0, 600, sec)
		num("merge", tr("Объединять за", "Merge within"), &s.Merge, 0, 600, sec)
		num("idle", tr("Порог бездействия", "Idle threshold"), &s.Idle, 1, 120, minutes)
		num("reset", tr("Сброс при простое", "Reset after idle"), &s.ResetIdle, 1, 240, minutes)
		num("grace", tr("Допуск ввода при ходьбе", "Input tolerance"), &s.Grace, 1, 120, sec)
		flag("read", tr("Режим чтения", "Reading mode"), &s.ReadMode)
		flag("watch", tr("Контроль при ходьбе", "Walk input check"), &s.Watch)
		flag("confirm", tr("Ждать «Я пошёл»", "Wait for confirmation"), &s.Confirm)
	case HoursSection:
		flag("hours", tr("Только в рабочее время", "Only in work hours"), &s.Hours)
		action("days", tr("Дни недели", "Weekdays"), weekSummary(*s))
		for i, d := range append([]string{tr("Общий", "Shared")}, DayNames(*s)...) {
			action("day"+strconv.Itoa(i), d, shiftName(*s, s.ShiftFor(i)))
		}
		w := s.ShiftFor(p.WorkDay)
		if p.WorkDay != 0 {
			active := s.Days&(1<<(p.WorkDay-1)) != 0
			flag("workday", tr("Рабочий день", "Work day"), &active)
		}
		action("template", tr("Шаблон", "Template"), shiftName(*s, w))
		action("from", tr("Начало", "Start"), TimeOfDay(w.From))
		action("to", tr("Окончание", "End"), TimeOfDay(w.To))
		flag("lunch", tr("Обед", "Lunch"), &w.Lunch)
		action("lunchfrom", tr("Начало обеда", "Lunch starts"), TimeOfDay(w.LunchFrom))
		action("lunchto", tr("Конец обеда", "Lunch ends"), TimeOfDay(w.LunchTo))
		action("copyshift", tr("Копировать", "Copy"), "")
		action("limit", tr("Лимит дня", "Daily limit"), TimeOfDay(s.Limit))
		action("busy", tr("Режим «Занят»", "Busy mode"), tr("Выбрать…", "Choose…"))
		action("mastertoday", tr("До завтра", "Until tomorrow"), tr("Отключить", "Disable"))
	case 4:
		choose("fullscreen", tr("На весь экран", "Full screen"), &s.Fullscreen, Policies(*s)...)
		choose("meeting", tr("Презентация / занят", "Presenting / busy"), &s.Meeting, Policies(*s)...)
		action("newrule", tr("Добавить программу", "Add application"), "+  .exe")
		action("rule", tr("Правила для программ", "Application rules"), fmt.Sprintf("%d  •  %s", len(s.Rules), tr("Изменить", "Edit")))
		action("calls", tr("Teams, Zoom, Webex", "Teams, Zoom, Webex"), tr("Добавить набор", "Add presets"))
	case 5:
		flag("silent", tr("Без звука", "Mute all"), &s.Quiet)
		flag("startsound", tr("Начало перерыва", "Start of break"), &s.StartSound)
		flag("endsound", tr("Конец перерыва", "End of break"), &s.Sound)
		flag("blinksound", tr("При моргании", "Blink reminder"), &s.BlinkSound)
		num("volume", tr("Громкость", "Volume"), &s.Volume, 0, 100, "%")
		choose("melody", tr("Мелодия", "Melody"), &s.Melody, tr("Авто", "Shuffle"), tr("Капля", "Drop"), tr("Стекло", "Glass"), tr("Рассвет", "Dawn"), tr("Своя", "Custom"))
		action("wav", tr("Свой звук WAV", "Custom WAV"), filepath.Base(s.CustomSound))
		action("listen", tr("Проверить громкость", "Test volume"), tr("Послушать", "Play"))
	case 6:
		name := s.Name
		if name == "" {
			name = tr("Без имени", "Anonymous")
		}
		action("name", tr("Обращение", "Your name"), name)
		choose("tone", tr("Стиль подсказок", "Prompt style"), &s.Tone, tr("Дружелюбный", "Friendly"), tr("Строгий", "Firm"), tr("С юмором", "Playful"), tr("Лаконичный", "Brief"), tr("Только свои", "Custom only"), tr("Без подсказок", "Off"))
		for i, list := range s.Phrases {
			action("phrases"+strconv.Itoa(i), s.Label(core.Kind(i)), fmt.Sprintf("%d  •  %s", len(list), tr("Изменить", "Edit")))
		}
		flag("caption", tr("Подпись к глазам", "Blink caption"), &s.Caption)
	case 7:
		action("profiles", tr("Текущий профиль", "Current profile"), p.profileName())
		action("saveprofile", tr("Сохранить профиль", "Save profile"), tr("Записать…", "Save…"))
		action("delprofile", tr("Удалить личный профиль", "Delete saved profile"), tr("Выбрать…", "Choose…"))
		action("import", tr("Загрузить настройки", "Import settings"), tr("Импорт JSON", "Import JSON"))
		action("export", tr("Настройки для коллег", "Share preferences"), tr("Экспорт JSON", "Export JSON"))
		action("resetall", tr("Заводские настройки", "Factory defaults"), tr("Сбросить…", "Reset…"))
	case VisibilitySection:
		choose("eyemode", tr("Видимость глаз", "Eye visibility"), &s.EyeMode, EyeModes(*s)...)
		flag("autoopacity", tr("Подбирать непрозрачность", "Adjust opacity automatically"), &s.AutoOpacity)
		num("opacity", tr("Вручную", "Manual"), &s.Alpha, 25, 100, "%")
		flag("nighteyes", tr("Мягче ночью", "Softer at night"), &s.NightEyes)
		action("nighthours", tr("Ночные часы", "Night hours"), nightRange(*s))
		action("preview", tr("Показать глаза", "Preview eyes"), tr("Показать", "Preview"))
	case GraphicsSection:
		choose("graphics", tr("Стиль", "Visual style"), &s.Graphics, tr("Объёмный 2.5D", "Sculpted 2.5D"), tr("Классический 2D", "Classic 2D"), tr("Минимализм", "Minimal"))
		choose("quality", tr("Качество", "Quality"), &s.Quality, tr("Авто", "Automatic"), tr("Экономичный", "Economy"), tr("Высокое", "High"), tr("Максимальное", "Ultra"))
		action("preview", tr("Показать глаза", "Preview eyes"), tr("Показать", "Preview"))
		action("testfar", tr("Проба взгляда вдаль", "Preview distance break"), tr("Показать", "Preview"))
		action("testwalk", tr("Проба прогулки", "Preview walk"), tr("Показать", "Preview"))
	case SceneSection:
		choose("farview", s.Label(core.Far), &s.FarView, SceneModes(*s)...)
		action("testfar", tr("Проба взгляда вдаль", "Preview distance break"), tr("Показать", "Preview"))
		choose("walkview", s.Label(core.Walk), &s.WalkView, SceneModes(*s)...)
		action("testwalk", tr("Проба прогулки", "Preview walk"), tr("Показать", "Preview"))
		flag("loop", tr("Анимация весь перерыв", "Animate throughout break"), &s.LoopScenes)
	case 8:
		action("version", tr("Версия LookAwayGo", "LookAwayGo version"), core.Version)
		action("date", tr("Дата релиза", "Release date"), core.ReleaseDate)
		action("brand", tr("Разработчик", "Studio"), "KovaLAB • Tech")
		action("author", tr("Автор", "Author"), "Koval Andrey Borisovich")
		action("folder", tr("Настройки на диске", "Data directory"), tr("Открыть", "Open"))
		action("help", tr("Горячие клавиши", "Shortcuts"), "F1")
		action("quit", tr("Завершить работу", "Exit application"), tr("Выход", "Quit"))
	}
	return rows
}
func (v *panelView) fields(x, y, w float64, rows []Field) {
	height := min(68., (v.h-y-98)/float64(len(rows)))
	if v.Page == "settings" && v.Section == 8 {
		height = min(height, 54)
	}
	v.Rect(x, y, w, height*float64(len(rows)), 17, v.Paper)
	for i, f := range rows {
		yy := y + float64(i)*height
		if i > 0 {
			v.Rect(x+14, yy, w-28, 1, 0, v.Border)
		}
		key := "opt:" + f.Key
		if v.Hover == key {
			v.Rect(x+4, yy+3, w-8, height-6, 11, v.Soft)
		}
		if f.Numeric() {
			v.numberRow(f, x, yy, w, height)
			continue
		}
		v.text(f.Title, x+15, yy+height/2, v.fitText(f.Title, 15, w*.52-14), true, v.Ink, 0)
		val := f.Value
		if f.Key == "wav" && val == "." {
			val = v.Config.Tr("Выбрать…", "Browse…")
		}
		if f.Flag != nil {
			col := v.Border
			dx := 0.
			if *f.Flag {
				col = v.Accent
				dx = 18
			}
			v.Rect(x+w-62, yy+height/2-12, 43, 24, 12, col)
			v.Dot(x+w-50+dx, yy+height/2, 9, v.Paper)
		} else {
			col := v.Accent
			if v.Section == 8 && i < 4 && v.Page == "settings" {
				col = v.Muted
			}
			val = trim(val, 30)
			v.text(val, x+w-16, yy+height/2, v.fitText(val, 15, w*.48-18), true, col, 2)
		}
		v.hit(x+4, yy+2, w-8, height-4, key)
	}
}
func (v *panelView) settings() {
	tr := v.Config.Tr
	secs := Sections(v.Config)
	v.heading(tr("Настройки", "Settings"), []string{
		tr("Тема, экраны для напоминаний, масштаб окна и запуск при входе.", "Theme, displays, size and startup preferences."),
		tr("Положение и размер глаз рассчитываются для каждого экрана.", "Placement is calculated per monitor."),
		tr("Режим чтения продолжает отсчёт без движения мыши.", "Reading mode counts time without keyboard or mouse input."),
		v.scheduleHint(),
		tr("Правила действуют для активного окна. Приложение не записывает его содержимое.", "Rules apply to the foreground window. Its contents are never recorded."),
		tr("Громкость меняется только для LookAwayGo.", "Volume affects only LookAwayGo."),
		tr("Свои фразы вводите по одной на строку.", "Enter one custom prompt per line."),
		tr("Профиль сохраняет параметры. Экспорт для коллег исключает имя и пути к файлам.", "Shared settings omit your name and local media paths."),
		tr("Отвернись от экрана и иди", "Look away and take a walk"),
		tr("Выберите, как выглядит каждый перерыв.", "Choose how each break looks."),
		tr("Стиль и качество анимации для всех экранов.", "Animation style and quality for all displays."),
		tr("Настройте яркость и непрозрачность глаз. Частота моргания останется прежней.", "Adjust eye brightness and opacity without changing blink frequency."),
	}[v.Section])
	w := 202.
	if v.Portrait {
		w = 165
	}
	for row, i := range []int{0, 1, VisibilitySection, GraphicsSection, SceneSection, 2, 3, 4, 5, 6, 7, 8} {
		name := secs[i]
		y := 188 + float64(row)*40
		key := fmt.Sprintf("section:%d", i)
		col := v.Muted
		if i == v.Section {
			v.Rect(32, y, w, 38, 11, v.Soft)
			col = v.Accent
		} else if v.Hover == key {
			col = v.Accent
		}
		v.text(name, 47, y+19, v.fitText(name, 16, w-24), true, col, 0)
		v.hit(32, y, w, 38, key)
	}
	s := v.Config
	if v.Section == VisibilitySection {
		v.visibilitySettings(49+w, v.w-81-w)
		return
	}
	if v.Section == HoursSection {
		v.hoursSettings(49+w, v.w-81-w)
		return
	}
	if v.Section == GraphicsSection {
		v.graphicsSettings(49+w, v.w-81-w)
		return
	}
	if v.Section == SceneSection {
		v.sceneSettings(49+w, v.w-81-w)
		return
	}
	v.fields(49+w, 188, v.w-81-w, v.Panel.Fields(&s))
	if v.Section == 8 {
		Logo(v.Local(v.w-83, 99, 1.2, 1))
		x, width := 49+w, v.w-81-w
		v.Rect(x, 578, width, 65, 14, v.Soft)
		v.Rect(x+13, 595, 60, 30, 9, v.Accent)
		v.text("FREE", x+43, 610, 14, true, v.On, 1)
		free := tr("Бесплатно для личного и рабочего использования", "Free for personal and business use")
		note := tr("Без рекламы, регистрации и подписок", "No ads, accounts or subscriptions")
		v.text(free, x+87, 598, v.fitText(free, 16, width-100), true, v.Ink, 0)
		v.text(note, x+87, 622, v.fitText(note, 14, width-100), false, v.Muted, 0)
		rights := "© 2026 KovaLAB • Tech. " + tr("Все права защищены.", "All rights reserved.")
		v.text(rights, x, 666, v.fitText(rights, 13, width), false, v.Muted, 0)
	}
	if v.Section == 4 {
		hint := tr("«До выхода» задерживает показ. «Заморозить» ставит часы на паузу.", "Defer holds due prompts. Freeze stops the clocks.")
		for i, line := range wrap(v.t, hint, v.Scale, v.w-81-w, 13) {
			v.text(line, 49+w, 628+float64(i*18), 13, false, v.Muted, 0)
		}
	}
}
