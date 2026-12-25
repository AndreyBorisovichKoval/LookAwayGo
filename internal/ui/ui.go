// Package ui draws the native window and the offline gallery using the same
// view. Hit targets are produced alongside their visual geometry.
package ui

import (
	"fmt"
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"slices"
	"time"
)

type Palette struct{ BG, Paper, Ink, Muted, Border, Accent, Soft, On int }

func Theme(dark bool) Palette {
	if dark {
		return Palette{0x111723, 0x1c2535, 0xf5f7ff, 0xb1c0d3, 0x314056, 0x56e1c4, 0x163b3c, 0x0a302c}
	}
	return Palette{0xf7f9fc, 0xffffff, 0x14233b, 0x53657c, 0xdce4ee, 0x007a69, 0xdaf5ee, 0xffffff}
}

type Hit struct {
	Rect   image.Rectangle
	Action string
}

func HitTest(hits []Hit, p image.Point) string {
	for i := len(hits) - 1; i >= 0; i-- {
		if p.In(hits[i].Rect) {
			return hits[i].Action
		}
	}
	return ""
}

type Panel struct {
	Displays                                []Screen
	WorkDay                                 int
	Page                                    string
	Section, Offset, Period, MonitorCount   int
	Selected                                core.Kind
	Now                                     time.Time
	Plan                                    core.Schedule
	History                                 core.Stats
	Profile                                 string
	Startup, Contrast                       bool
	Running                                 string
	Config                                  core.Settings
	Dark, Portrait, Timers, Editing, Paused bool
	Hover, Focus, Note                      string
	Poses                                   map[string]eyes.Pose
}
type panelView struct {
	surface
	Palette
	Panel
	w, h float64
	hits []Hit
}

func PanelImage(t *Type, p Panel, width, height int) (*image.RGBA, []Hit) {
	t.japanese = p.Config.Locale == "ja"
	w, h := Dimensions(p.Portrait)
	c := paint.New(width, height, min(float64(width)/float64(w), float64(height)/float64(h)))
	v := panelView{surface: surface{c, t}, Palette: Theme(p.Dark), Panel: p, w: float64(w), h: float64(h)}
	if v.Page == "" {
		v.Page = "eyes"
		if v.Timers {
			v.Page = "timers"
		}
	}
	if v.Now.IsZero() {
		v.Now = time.Now()
	}
	if p.Contrast || p.Config.Theme == 3 {
		v.Palette = Palette{0x000000, 0x101010, 0xffffff, 0xf0f0f0, 0x999999, 0xffe733, 0x273343, 0x000000}
	}
	v.Clear(v.BG)
	v.header()
	switch v.Page {
	case "eyes":
		v.gallery()
	case "home":
		v.overview()
	case "timers":
		v.timers()
	case "settings":
		v.settings()
	case "stats":
		v.stats()
	}
	v.footer()
	for _, hit := range v.hits {
		if hit.Action == p.Focus {
			r := hit.Rect
			for _, edge := range []image.Rectangle{
				image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2), image.Rect(r.Min.X, r.Max.Y-2, r.Max.X, r.Max.Y),
				image.Rect(r.Min.X, r.Min.Y, r.Min.X+2, r.Max.Y), image.Rect(r.Max.X-2, r.Min.Y, r.Max.X, r.Max.Y),
			} {
				for y := edge.Min.Y; y < edge.Max.Y; y++ {
					for x := edge.Min.X; x < edge.Max.X; x++ {
						c.SetRGBA(x, y, paint.Color(v.Accent))
					}
				}
			}
		}
	}
	return c.RGBA, v.hits
}
func (v *panelView) hit(x, y, w, h float64, key string) {
	v.hits = append(v.hits, Hit{image.Rect(v.X(x), v.Y(y), v.X(x+w), v.Y(y+h)), key})
}
func (v *panelView) button(x, y, w, h float64, label, key string, active bool) {
	bg, fg := v.Paper, v.Ink
	if active {
		bg, fg = v.Accent, v.On
	}
	if v.Hover == key {
		bg = paint.Mix(bg, fg, .1)
	}
	if !active {
		v.Rect(x, y, w, h, 11, v.Border)
		v.Rect(x+1, y+1, w-2, h-2, 10, bg)
	} else {
		v.Rect(x, y, w, h, 11, bg)
	}
	v.text(label, x+w/2, y+h/2, v.fitText(label, 15, w-12), true, fg, 1)
	v.hit(x, y, w, h, key)
}
func Logo(c paint.Canvas) {
	c.Rect(0, 0, 40, 40, 13, 0x047e71)
	c.Fill(paint.M(4, 20).Q(20, -1, 36, 20).Q(20, 41, 4, 20), 0xffffff)
	c.Dot(20, 20, 8, 0x062f3a)
	c.Dot(20, 20, 4, 0x42e3bd)
	c.Star(25, 15, 4, 0xffffff)
}
func (v *panelView) header() {
	tr := v.Config.Tr
	v.Rect(0, 0, v.w, 77, 0, v.Paper)
	v.Rect(0, 76, v.w, 1, 0, v.Border)
	Logo(v.Local(26, 18, 1, 1))
	x := 226.
	if v.Portrait {
		x = 83
	} else {
		v.text("LookAwayGo", 78, 37, 22, true, v.Ink, 0)
	}
	names := []string{tr("Обзор", "Home"), tr("Глаза", "Eyes"), tr("Таймеры", "Timers"), tr("Настройки", "Settings"), tr("Статистика", "Statistics")}
	w := (v.w - x - 138) / 5
	for i, key := range []string{"home", "eyes", "timers", "settings", "stats"} {
		col := v.Muted
		if key == v.Page {
			v.Rect(x, 19, w, 39, 11, v.Soft)
			col = v.Accent
		} else if key == v.Hover {
			col = v.Accent
		}
		v.text(names[i], x+w/2, 37, v.fitText(names[i], 15, w-8), true, col, 1)
		v.hit(x, 19, w, 39, key)
		x += w
	}
	label, col := tr("В работе", "Active"), v.Accent
	if active, lunch := v.Config.HoursAt(v.Now); !active {
		label, col = tr("Вне смены", "Off shift"), v.Muted
		if lunch {
			label, col = tr("Обед", "Lunch"), 0xd88c2a
		}
	}
	if v.Paused {
		label, col = tr("На паузе", "Paused"), 0xdD8923
	}
	if v.Config.Muted(v.Now) {
		label, col = tr("Выкл.", "Off"), v.Muted
	}
	v.Dot(v.w-107, 38, 5, col)
	v.text(label, v.w-94, 37, v.fitText(label, 15, 82), true, v.Ink, 0)
	v.hit(v.w-123, 16, 111, 44, "pause")
}
func (v *panelView) footer() {
	tr := v.Config.Tr
	y := v.h - 79
	v.Rect(0, y, v.w, 79, 0, v.Paper)
	v.Rect(0, y, v.w, 1, 0, v.Border)
	label := tr("Изменения сохраняются автоматически", "Changes are saved automatically")
	if v.Page == "eyes" {
		if v.Config.Style == eyes.Auto {
			label = fmt.Sprintf(tr("В режиме «Авто»  ·  %d из %d", "Auto mode  ·  %d of %d"), len(v.Config.Pool()), len(eyes.Catalog))
		} else {
			st, _ := eyes.Find(v.Config.Style)
			label = tr("Выбрано  ·  ", "Selected  ·  ") + EyeName(v.Config, st)
		}
		if v.Config.Animation != "" {
			label = tr("Своя анимация", "Custom animation")
		}
	}
	if v.Page == "home" || v.Page == "stats" {
		label = "KovaLAB • Tech  /  " + core.Version
	}
	if v.Note != "" {
		label = v.Note
	}
	if v.Page == "eyes" {
		v.button(v.w-362, y+17, 156, 44, tr("Предпросмотр", "Preview"), "preview", false)
	} else if v.Page == "home" {
		v.button(v.w-362, y+17, 156, 44, tr("Режим «Занят»", "Busy mode"), "busy", false)
	}
	v.text(trim(label, int((v.w-402)/8)), 32, y+39, 14, false, v.Muted, 0)
	v.button(v.w-194, y+17, 162, 44, tr("Свернуть в трей", "Minimize to tray"), "hide", true)
}
func EyeName(cfg core.Settings, s eyes.Style) string {
	for i, eye := range eyes.Catalog {
		if eye.ID == s.ID {
			return cfg.Tr(s.Name, [...]string{"Lagoon", "Lynx", "Pulse", "Aster", "Panda", "Riviera", "Owl", "Pixel", "Matcha", "Ink", "Mocha", "Cosmos", "Aurora", "Atlas"}[i])
		}
	}
	return s.Name
}

func (v *panelView) gallery() {
	tr := v.Config.Tr
	v.text(tr("Коллекция глаз", "Eye collection"), 32, 119, 30, true, v.Ink, 0)
	subtitle := tr("Все пары по очереди, каждый круг в новом порядке.", "Each pair appears once per round, in a new order.")
	if v.Config.Style != eyes.Auto {
		subtitle = tr("Выбрана одна пара. Включите «Авто», чтобы чередовать стили.", "One style selected. Use Auto to shuffle the collection.")
	}
	if v.Editing {
		subtitle = tr("Отметьте пары для «Авто». Оставьте хотя бы одну.", "Choose at least one pair for Auto mode.")
	}
	v.text(subtitle, 33, 156, v.fitText(subtitle, 16, v.w-66), false, v.Muted, 0)
	v.button(v.w-261, 99, 111, 40, tr("Авто", "Auto"), "auto", v.Config.Style == eyes.Auto && v.Config.Animation == "")
	label := tr("Состав", "Edit set")
	if v.Editing {
		label = tr("Готово", "Done")
	}
	v.button(v.w-139, 99, 107, 40, label, "edit", v.Editing)
	columns := 4
	if v.Portrait {
		columns = 3
	}
	const gap = 12.
	tw := (v.w - 64 - float64(columns-1)*gap) / float64(columns)
	for i, s := range eyes.Catalog {
		rows := (len(eyes.Catalog) + columns - 1) / columns
		th := (v.h - 79 - 185 - 16 - float64(rows-1)*gap) / float64(rows)
		x, y := 32+float64(i%columns)*(tw+gap), 185+float64(i/columns)*(th+gap)
		width := tw
		if i >= 12 {
			width = (v.w - 64 - gap) / 2
			x = 32 + float64(i-12)*(width+gap)
		}
		key := "pick:" + s.ID
		selected := v.Config.Style == s.ID && v.Config.Animation == ""
		excluded := slices.Contains(v.Config.Excluded, s.ID)
		if v.Editing {
			selected = !excluded
		}
		bg, fg := s.Tint, 0x18263b
		if v.Dark {
			bg = [...]int{0x95dccf, 0xf4cd94, 0xa8c8ff, 0xd4b8f9, 0xb6c3e4, 0xffb6b7, 0xefd3a5, 0x91dce8, 0xbde298, 0xf4bada, 0xe8c3a8, 0xb4b7fc, 0xf4c7af, 0xa5d2ea}[i]
		}
		if (v.Editing || v.Config.Style == eyes.Auto) && excluded {
			bg = paint.Mix(bg, v.BG, .85)
			fg = v.Muted
		}
		if selected || v.Hover == key {
			col := v.Accent
			if !selected {
				col = paint.Mix(v.Accent, v.BG, .55)
			}
			v.Rect(x-3, y-3, width+6, th+6, 20, col)
		}
		v.Rect(x, y, width, th, 18, bg)
		pose, ok := v.Poses[s.ID]
		if !ok {
			pose = eyes.Pose{Open: 1}
		}
		imgw := min(width*.79, (th-34)*2)
		center, mid := x+width/2, y+(th-32)/2
		tx, ty := x+16, y+th-21
		cx, cy := x+width-27, ty
		if i >= 12 {
			imgw = min(width*.6, th*2)
			center, mid = x+imgw/2+6, y+th/2
			tx, ty = x+imgw+12, mid
			cy = mid
		}
		eyes.DrawStyle(v.Canvas, s.ID, center, mid, imgw, pose, v.Config.Graphics, v.Config.Quality, false)
		v.text(EyeName(v.Config, s), tx, ty, 16, true, fg, 0)
		v.hit(x, y, width, th, key)
		action := "play:" + s.ID
		if v.Editing {
			v.Dot(cx, cy, 13, v.Paper)
			if selected {
				v.Dot(cx, cy, 13, v.Accent)
				v.Line(cx-5, cy, cx-1, cy+4, 2.5, v.On)
				v.Line(cx-1, cy+4, cx+6, cy-4, 2.5, v.On)
			}
		} else {
			col := paint.Mix(s.Tint, 0xffffff, .7)
			if v.Hover == action {
				col = 0xffffff
			}
			v.Dot(cx, cy, 15, col)
			v.Fill(paint.M(cx-3, cy-6).L(cx+6, cy).L(cx-3, cy+6), 0x26334c)
			v.hit(cx-20, cy-20, 40, 40, action)
		}
	}
}
