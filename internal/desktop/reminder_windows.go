package desktop

import (
	"image"
	"math"
	"math/rand/v2"
	"strconv"
	"time"
	"unsafe"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/media"
	"lookawaygo/internal/scenes"
	"lookawaygo/internal/ui"
)

const layeredTool = 0x08080088

type overlay struct {
	renderer              ui.Renderer
	card                  ui.CardRenderer
	hwnd, shade, bar      uintptr
	area, button, barRect image.Rectangle
	buffer, barDIB        *dib
	bg                    ui.Backdrop
	darkArt               bool
	screen                image.Rectangle
	opacity               opacityRamp
	dim, shadeAlpha       byte
	hits, barHits         []ui.Hit
}
type reminder struct {
	quality                                                 int
	cadence                                                 uintptr
	frameCost                                               time.Duration
	view                                                    int
	motion                                                  time.Duration
	lastMotion                                              time.Duration
	loop, reduced                                           bool
	framePeriod                                             uintptr
	k                                                       core.Kind
	id, text                                                string
	started, nextSample, previous, emergency                time.Time
	duration, elapsed                                       time.Duration
	count, remaining, level, position                       int
	demo, warning, confirm, paused, watching, daily, manual bool
	anim                                                    *media.Animation
	views                                                   []*overlay
}

func (r *reminder) isEyes() bool { return r.k == core.Blink && !r.warning && !r.daily }
func (r *reminder) notice() ui.Notice {
	return ui.Notice{Kind: r.k, Mode: r.view, Warning: r.warning, Daily: r.daily, Motion: r.motion.Seconds()}
}
func (r *reminder) wantsText() bool {
	return !r.warning && !r.daily && (!r.notice().Illustrated() || r.view == core.SceneWithText)
}
func (r *reminder) period() uintptr {
	if r.reduced || r.paused {
		return 0
	}
	if !r.isEyes() && (!r.notice().Illustrated() || !r.loop && r.motion >= scenes.Cycle*time.Second) {
		return 0
	}
	if r.quality == eyes.Economy {
		return 50
	}
	if r.quality == eyes.Adaptive {
		return max(16, r.cadence)
	}
	return 16
}

// Use measured cost of recent frames rather than hardware names. Leave room
// for the message pump and keep the native pixel count at all refresh rates.
func (r *reminder) adjust(cost time.Duration) {
	if r.quality != eyes.Adaptive || r.period() == 0 {
		return
	}
	r.frameCost += (cost - r.frameCost) / 4
	if r.frameCost > 28*time.Millisecond || r.cadence == 50 && r.frameCost > 21*time.Millisecond {
		r.cadence = 50
	} else if r.frameCost > 15*time.Millisecond {
		r.cadence = 33
	} else if r.frameCost < 11*time.Millisecond {
		r.cadence = 16
	}
}
func renderWidth(width, quality int) int {
	if quality == eyes.Economy {
		return min(1280, width)
	}
	return width
}

func (a *app) syncFrames() {
	r := a.running
	period := r.period()
	if period == r.framePeriod {
		return
	}
	if period == 0 {
		user("KillTimer", a.h, 2)
	} else {
		user("SetTimer", a.h, 2, period, 0)
	}
	r.framePeriod = period
}
func (r *reminder) advanceMotion(dt time.Duration) {
	if r.paused || !r.notice().Illustrated() || r.reduced {
		return
	}
	r.motion += dt
	if !r.loop {
		r.motion = min(r.motion, scenes.Cycle*time.Second)
	}
}
func (r *reminder) close() {
	for _, v := range r.views {
		for _, h := range []uintptr{v.bar, v.hwnd, v.shade} {
			if h != 0 {
				user("DestroyWindow", h)
			}
		}
		v.buffer.close()
		v.barDIB.close()
	}
	r.views = nil
}

// Raise each topmost layer in painting order without taking focus. The
// shade is created last, so creation order alone puts it above the card.
func (v *overlay) stack(show bool) {
	flags := uintptr(0x13) // SWP_NOMOVE | SWP_NOSIZE | SWP_NOACTIVATE
	if show {
		flags |= 0x40
	}
	for _, h := range []uintptr{v.shade, v.hwnd, v.bar} {
		if h != 0 && user("SetWindowPos", h, ^uintptr(0), 0, 0, 0, 0, flags) == 0 && show {
			user("ShowWindow", h, 4)
		}
	}
}
func (r *reminder) show() {
	for _, v := range r.views {
		v.stack(true)
	}
}

// A video, a window switch or a newly opened document should never make
// the opacity jump between samples. Keep the frame artwork stable.
type opacityRamp struct {
	start    time.Duration
	from, to float64
}

func (r opacityRamp) at(elapsed time.Duration) float64 {
	return r.from + (r.to-r.from)*core.Ease(float64(elapsed-r.start)/float64(400*time.Millisecond))
}
func (r *opacityRamp) update(elapsed time.Duration, n int, immediate bool) {
	if r.to == 0 || immediate {
		*r = opacityRamp{elapsed, float64(n), float64(n)}
		return
	}
	if float64(n) != r.to {
		*r = opacityRamp{elapsed, r.at(elapsed), float64(n)}
	}
}
func (v *overlay) fadeShade(fade float64) {
	if v.shade == 0 {
		return
	}
	level := byte(float64(v.dim)*fade + .5)
	if level != v.shadeAlpha && user("SetLayeredWindowAttributes", v.shade, 0, uintptr(level), 2) != 0 {
		v.shadeAlpha = level
	}
}
func (r *reminder) target(h uintptr, p image.Point) string {
	for _, v := range r.views {
		if h == v.hwnd {
			return ui.HitTest(v.hits, p)
		}
		if h == v.bar {
			return ui.HitTest(v.barHits, p)
		}
	}
	return ""
}
func (a *app) createOverlays() {
	r, s := a.running, a.Config
	all := screens()
	pos := cursor()
	if s.Monitor > 0 {
		idx := ui.DisplayIndex(all, s)
		if s.Monitor == 1 {
			area := monitor(user("MonitorFromWindow", user("GetForegroundWindow"), 2)).Bounds
			for i, m := range all {
				if m.Bounds == area {
					idx = i
				}
			}
		} else if s.Monitor == 2 {
			for i, m := range all {
				if pos.In(m.Bounds) {
					idx = i
				}
			}
		}
		if idx < 0 || idx >= len(all) {
			idx = ui.PrimaryIndex(all)
		}
		all = all[idx : idx+1]
	}
	for _, screen := range all {
		sc := screen
		sc.DPI = int(sc.Scale() * 96 * float64(max(100, s.Scale)) / 100)
		area := sc.NoticeArea(r.notice().Height())
		ex := uintptr(layeredTool)
		v := &overlay{}
		if r.isEyes() {
			area = screen.EyeArea(s.Size, s.WidthPercent, s.Caption, r.position, s.X, s.Y, pos)
			ex |= 0x20
			v.screen = screen.Bounds
			v.bg, v.darkArt = background(area, false, a.Dark)
			v.opacity.update(r.elapsed, ui.EyeOpacity(s, v.bg), true)
			if !r.demo || s.Caption {
				height := 44
				if s.Caption {
					height = 80
				}
				box := ui.Center(screen.Work, int(290*screen.Scale()), int(float64(height)*screen.Scale()))
				x := max(screen.Work.Min.X, min(area.Min.X+(area.Dx()-box.Dx())/2, screen.Work.Max.X-box.Dx()))
				y := area.Max.Y + 9
				if y+box.Dy() > screen.Work.Max.Y {
					y = max(screen.Work.Min.Y, area.Min.Y-box.Dy()-9)
				}
				v.barRect = box.Add(image.Pt(x, y).Sub(box.Min))
			}
		} else if r.warning || r.level == 0 {
			area = sc.Place(area, 8, 0, 0, pos)
			if area.Min.X >= sc.Work.Min.X+14 && area.Min.Y >= sc.Work.Min.Y+14 {
				area = area.Add(image.Pt(-14, -14))
			}
		}
		v.area = area
		v.hwnd = newWindow(ex, 0x80000000, area)
		if v.hwnd == 0 {
			continue
		}
		v.buffer = newDIB(area.Dx(), area.Dy())
		if v.buffer == nil {
			user("DestroyWindow", v.hwnd)
			continue
		}
		if !v.barRect.Empty() {
			v.barDIB = newDIB(v.barRect.Dx(), v.barRect.Dy())
			if v.barDIB != nil {
				v.bar = newWindow(layeredTool, 0x80000000, v.barRect)
			}
		}
		// A separate, click-through black plane avoids 4K-sized animation buffers.
		if !r.warning && !r.daily && r.level > 0 && s.Dim > 0 {
			b := screen.Bounds
			v.shade = user("CreateWindowExW", layeredTool|0x20, uintptr(unsafe.Pointer(utf("STATIC"))), 0, 0x80000004,
				uintptr(b.Min.X), uintptr(b.Min.Y), uintptr(b.Dx()), uintptr(b.Dy()), 0, 0, instance, 0)
			dim := s.Dim
			if r.level == 3 {
				dim = max(dim, 88)
			}
			if r.isEyes() {
				dim /= 2
			}
			v.dim = byte(dim * 255 / 100)
			if !r.isEyes() || s.Reduced {
				v.shadeAlpha = v.dim
			}
			if v.shade != 0 && user("SetLayeredWindowAttributes", v.shade, 0, uintptr(v.shadeAlpha), 2) == 0 {
				user("DestroyWindow", v.shade)
				v.shade = 0
			}
		}
		r.views = append(r.views, v)
	}
	r.remaining = -1
}

func (a *app) start(k core.Kind, id string, demo bool) {
	a.begin(&reminder{k: k, id: id, demo: demo, manual: true}, core.Allow)
}
func (a *app) begin(r *reminder, policy int) {
	if a.running != nil {
		if !a.running.demo {
			a.Note = a.Config.Tr("Сначала завершите текущий перерыв", "Finish the current break first")
			return
		}
		a.cancel()
	}
	s, k := a.Config, r.k
	t := s.At(k)
	r.quality = s.Quality
	r.view, r.loop, r.reduced = s.BreakView(k), s.LoopScenes, s.Reduced
	r.level = t.Level
	if policy == core.Gentle || r.daily {
		r.level = 0
	}
	r.duration = t.Duration()
	r.count = s.Count
	if r.demo && !r.isEyes() {
		r.duration = min(r.duration, 8*time.Second)
		r.count = min(r.count, int(r.duration/time.Second))
	}
	if r.warning {
		r.duration = max(time.Second, time.Until(a.plan.Due[k]))
	}
	if r.daily {
		r.duration = time.Duration(s.Limit) * time.Minute
	}
	r.confirm = k == core.Walk && !r.warning && !r.daily && !r.demo && s.Confirm && r.level != 0
	r.position = s.Position
	if r.position == 10 {
		r.position = rand.IntN(9)
	}
	next := a.bag
	if r.isEyes() && r.id == "" {
		if s.Animation != "" {
			anim, err := media.Load(s.Animation)
			if err != nil {
				a.Note = s.Tr("Файл недоступен, показан встроенный стиль", "Using a built-in style instead")
			} else {
				r.anim = anim
			}
		}
		if r.anim == nil {
			r.id, next = a.bag.Next(s)
		}
	}
	var b core.Bag
	if r.wantsText() {
		r.text, b = s.Prompt(k, a.mix.Text[min(k, core.Walk)])
	}
	a.running = r
	a.createOverlays()
	r.started = time.Now()
	r.previous = r.started
	r.nextSample = r.started.Add(time.Second)
	if !a.frame(r.started) {
		r.close()
		a.running = nil
		if !r.demo {
			a.plan.Snooze(k, time.Now(), s)
		}
		a.Note = s.Tr("Не удалось показать напоминание", "Reminder failed")
		a.invalidate()
		return
	}
	r.show()
	if r.isEyes() {
		r.started = time.Now()
		r.previous = r.started
	}
	if !r.demo && !r.warning && !r.daily {
		if r.isEyes() && s.Style == eyes.Auto && r.anim == nil {
			a.bag = next
			if err := core.Save(a.statePath, next); err != nil {
				a.Note = s.Tr("Ошибка записи очереди", "Queue save error")
			}
		}
		if k <= core.Walk && r.wantsText() && (!r.isEyes() || s.Caption) && r.text != "" {
			a.mix.Text[k] = b
			a.persistMix()
		}
		if k == core.Blink && s.BlinkSound || k != core.Blink && s.StartSound {
			a.play(false, false)
		}
	}
	user("RegisterHotKey", a.h, 1, 0x4003, 0x20)
	a.syncFrames()
	a.tray(1)
	a.invalidate()
}

func (a *app) frame(now time.Time) bool {
	r, s := a.running, a.Config
	secs := max(0, int(math.Ceil((r.duration - r.elapsed).Seconds())))
	if !r.isEyes() && r.remaining == secs && r.lastMotion == r.motion {
		return true
	}
	r.lastMotion = r.motion
	first := r.remaining < 0
	if !first && r.quality == eyes.Adaptive && r.framePeriod != 0 {
		started := time.Now()
		defer func() {
			before := r.period()
			r.adjust(time.Since(started))
			if before != r.period() {
				a.syncFrames()
			}
		}()
	}
	r.remaining = secs
	progress := min(1, max(0, float64(r.elapsed)/float64(max(1, r.duration))))
	sample := !now.Before(r.nextSample)
	if sample {
		r.nextSample = now.Add(time.Second)
	}
	visible := false
	type frameKey struct {
		width int
		bg    ui.Backdrop
		dark  bool
	}
	frames := map[frameKey]*dib{}

	cards := map[int]*overlay{}
	for _, v := range r.views {
		alpha := byte(255)
		if r.isEyes() {
			if !s.AutoOpacity {
				v.opacity.update(r.elapsed, s.Alpha, true)
			} else if sample && !s.Reduced && v.area.Min.Y >= v.screen.Min.Y+5 && v.area.Max.Y+5 <= v.screen.Max.Y {
				bg, _ := background(v.area, true, a.Dark)
				v.opacity.update(r.elapsed, ui.EyeOpacity(s, bg), false)
			}
			night := s.NightAt(r.started)
			darkArt := v.darkArt || night
			pose := eyes.Timed(r.id, progress, r.count, s.Speed, r.duration.Seconds())
			if s.Reduced {
				pose = eyes.Pose{Open: 1}
			} else if s.Follow {
				offset := cursor().Sub(v.area.Min.Add(v.area.Max).Div(2))
				dist := max(80., math.Hypot(float64(offset.X), float64(offset.Y)))
				pose.LookX = 5 * float64(offset.X) / dist
				pose.LookY = 3 * float64(offset.Y) / dist
			}
			key := frameKey{v.buffer.w, v.bg, darkArt}
			if previous := frames[key]; previous != nil && !s.Follow {
				copy(v.buffer.pix, previous.pix)
				v.buffer.resize.source = nil
			} else {
				width := renderWidth(v.buffer.w, s.Quality)
				im := v.renderer.Eyes(r.id, width, pose, v.bg, s.Graphics, s.Quality, darkArt)
				if r.anim != nil {
					ms := int(r.elapsed.Milliseconds()) * s.Speed / 100
					if s.Reduced {
						ms = 0
					}
					r.anim.Draw(im, ms)
				}
				tone := ui.EyeTone(s, night)
				if eyes.Human(r.id) && r.anim == nil {
					v.buffer.scalePortrait(im, tone, pose, s.Quality != eyes.Economy)
				} else {
					v.buffer.scaleWithTone(im, tone)
				}
				frames[key] = v.buffer
			}

			fade := s.EyeFade(r.elapsed, r.duration)
			v.fadeShade(fade)
			alpha = byte(255*fade*v.opacity.at(r.elapsed)/100 + .5)
			if v.bar != 0 && first {
				im, hits := ui.Badge(a.fonts, s, r.text, v.barDIB.w, v.barDIB.h, a.Dark || darkArt, r.demo)
				v.barHits = hits
				v.barDIB.copy(im)
				v.barDIB.show(v.bar, v.barRect, 255)
			}
		} else if prev := cards[v.buffer.w]; prev != nil {
			copy(v.buffer.pix, prev.buffer.pix)
			v.hits, v.button = prev.hits, prev.button
		} else {
			cards[v.buffer.w] = v
			title, text := s.Label(r.k), r.text
			if r.warning {
				text = s.Tr("Завершите текущее дело или начните сейчас.", "Finish your task or start now.")
			}
			if r.daily {
				title = s.Tr("Время за компьютером", "Time at your desk")
				text = s.Tr("Вы достигли дневного лимита.", "You reached your daily limit.")
			}
			n := r.notice()
			n.Title, n.Text, n.Level, n.Demo, n.Confirm = title, text, r.level, r.demo, r.confirm
			n.Paused, n.Watching, n.Dark, n.Contrast = r.paused, r.watching, a.Dark, a.Contrast
			n.Seconds, n.Total = secs, max(1, int(math.Ceil(r.duration.Seconds())))
			s.Reduced = r.reduced
			im, hits := v.card.Frame(a.fonts, n, s, v.buffer.w)
			v.hits = hits
			v.button = hits[0].Rect
			v.buffer.copy(im)
		}
		if v.buffer.show(v.hwnd, v.area, alpha) {
			visible = true
		}
	}
	return visible
}
func (a *app) cancel() {
	if a.running == nil {
		return
	}
	r := a.running
	a.running = nil
	user("KillTimer", a.h, 2)
	user("UnregisterHotKey", a.h, 1)
	r.close()
	a.tray(1)
	a.invalidate()
}
func (a *app) finish(later bool) {
	if later {
		a.respond("later")
	} else {
		a.respond("done")
	}
}
func (a *app) respond(key string) {
	r := a.running
	if r == nil {
		return
	}
	s := a.Config
	if key == "more" {
		choices := s.Quick
		var items []string
		for _, n := range choices {
			items = append(items, strconv.Itoa(n)+s.Tr(" мин", " min"))
		}
		i := a.popup(append(items, s.Tr("Своё время…", "Custom…")), -1)
		if i < 0 || a.running != r {
			return
		}
		if i == len(choices) {
			n, ok := a.pickDuration(s.Tr("Отложить", "Snooze"), s.Snooze, 1, 240)
			if !ok || a.running != r {
				return
			}
			s.Snooze = n
		} else {
			s.Snooze = choices[i]
		}
		key = "later"
	}
	now := time.Now()
	if key == "wait" && (r.warning || r.daily || r.confirm || r.isEyes()) {
		return
	}
	if key == "wait" {
		r.paused = !r.paused
		a.syncFrames()
		r.previous = now
		r.remaining = -1
		a.frame(now)
		return
	}
	if key == "begin" && r.confirm {
		r.confirm = false
		r.previous = now
		r.remaining = -1
		a.frame(now)
		return
	}
	a.cancel()
	if r.demo {
		return
	}
	if r.daily {
		if key == "later" {
			a.limit.Later = now.Add(time.Duration(s.Snooze) * time.Minute)
		} else {
			a.limit.Acknowledged = true
		}
		a.persistLimit()
		return
	}
	if key == "begin" && r.warning {
		a.begin(&reminder{k: r.k, manual: true}, core.Allow)
		return
	}
	if key == "later" {
		a.plan.Snooze(r.k, now, s)
	} else if r.isEyes() {
		a.plan.BlinkDone(r.started, now, s)
	} else if key == "skip" {
		a.plan.Complete(r.k, now, s)
	} else {
		a.plan.Complete(r.k, now, s)
		if r.k == core.Walk {
			a.streak = 0
		}
		if r.k != core.Blink && s.Sound {
			a.play(true, false)
		}
	}
	if s.Stats {
		a.History.Record(now, r.k, key, int(r.duration/time.Second), 0)
		a.persistStats()
	}
	a.tray(1)
}
func (a *app) refreshReminder(now time.Time) {
	r := a.running
	dt := max(time.Duration(0), now.Sub(r.previous))
	r.previous = now
	if user("GetAsyncKeyState", 17)&0x8000 != 0 && user("GetAsyncKeyState", 16)&0x8000 != 0 && user("GetAsyncKeyState", 18)&0x8000 != 0 && user("GetAsyncKeyState", 27)&0x8000 != 0 {
		if r.emergency.IsZero() {
			r.emergency = now
		}
		if now.Sub(r.emergency) >= 3*time.Second {
			a.respond("later")
			return
		}
	} else {
		r.emergency = time.Time{}
	}
	if r.daily {
		return
	}
	if r.warning {
		if !r.manual {
			policy := a.policy()
			if policy == core.Freeze || policy == core.Hold || policy == core.Chime {
				a.cancel()
				return
			}
		}
		r.elapsed = r.duration - a.plan.Due[r.k].Sub(now)
		if r.elapsed >= r.duration {
			k := r.k
			a.cancel()
			a.begin(&reminder{k: k}, a.policy())
			return
		}
	} else {
		r.advanceMotion(dt)
		a.syncFrames()
		watch := !r.demo && r.k == core.Walk && !r.confirm && !r.paused && (a.Config.Watch || r.level == 3) && idleTime() < time.Duration(a.Config.Grace)*time.Second
		if r.watching != watch {
			r.watching = watch
			r.remaining = -1
		}
		if !r.confirm && !r.paused && !r.watching {
			r.elapsed += dt
		}
		if r.elapsed >= r.duration {
			a.finish(false)
			return
		}
	}
	a.frame(now)
}
func (a *app) persistStats() {
	if a.History == nil {
		return
	}
	if err := core.Save(a.path("stats.json"), a.History); err != nil {
		a.Note = a.Config.Tr("Ошибка записи статистики", "Stats save error")
	}
}
func (a *app) persistLimit() {
	if a.Config.Limit > 0 {
		_ = core.Save(a.path("limit.json"), a.limit)
	}
}
func (a *app) tick(now time.Time) {
	if a.locked || a.sleeping {
		return
	}
	if a.modal > 0 || a.drag != nil {
		if a.running != nil {
			a.running.previous = now
		}
		return
	}
	s := a.Config
	if r := a.running; r != nil {
		if !r.demo && !r.manual && (!s.InHours(now) || s.Muted(now) ||
			r.daily && !a.limit.Due(now, s) || !r.daily && !s.Enabled(r.k, now)) {
			a.cancel()
			return
		}
		// The blink overlay and advance notices do not interrupt work.
		// The animation timer may run at 60 Hz, so sample at most once a second.
		if !r.demo && (r.isEyes() || r.warning) && (s.Stats || s.Limit > 0) &&
			!now.Before(a.nextWork) && !a.plan.Paused() && s.InHours(now) && !s.Muted(now) && a.policy() != core.Freeze {
			a.recordWork(now, idleTime())
		}
		a.refreshReminder(now)
		return
	}
	if !now.Before(a.nextRefresh) {
		a.nextRefresh = now.Add(time.Second)
		refreshNight := a.Page == "settings" && a.Section == ui.VisibilitySection && s.NightAt(now) != s.NightAt(a.Now)
		if (a.Page == "home" || refreshNight) && user("IsWindowVisible", a.h) != 0 {
			a.invalidate()
		}
	}
	if !now.Before(a.nextTip) {
		a.tray(1)
		a.nextTip = now.Add(15 * time.Second)
	}
	if a.plan.Paused() && !a.plan.ResumeAt.IsZero() && !now.Before(a.plan.ResumeAt) {
		a.plan.Resume(a.plan.ResumeAt)
		a.Paused = false
		a.tray(1)
		a.invalidate()
	}
	if !s.InHours(now) {
		if !a.outside {
			a.tray(1)
			a.invalidate()
		}
		a.outside = true
		return
	}
	if a.outside {
		a.outside = false
		if !a.plan.Paused() {
			a.plan.Return(now, s)
		}
		a.tray(1)
		a.invalidate()
	}
	policy := a.policy()
	idle := idleTime()
	k, warn, ok := a.plan.Advance(now, s, idle, policy)
	if a.Paused != a.plan.Paused() {
		a.Paused = a.plan.Paused()
		a.invalidate()
		a.tray(1)
	}
	if a.Paused || s.Muted(now) || policy == core.Freeze {
		return
	}
	if a.limit.Due(now, s) && policy == core.Allow {
		a.begin(&reminder{k: core.Walk, daily: true}, policy)
		return
	}
	a.recordWork(now, idle)
	if !ok {
		return
	}
	if policy == core.Chime {
		if !warn {
			a.play(false, false)
			a.plan.Restart(k, now, s)
		}
		return
	}
	a.begin(&reminder{k: k, warning: warn}, policy)
}

func (a *app) recordWork(now time.Time, idle time.Duration) {
	s := a.Config
	if now.Before(a.nextWork) || !s.Stats && s.Limit == 0 {
		return
	}
	if a.nextWork.IsZero() || now.Sub(a.nextWork) >= time.Second {
		a.nextWork = now
	}
	a.nextWork = a.nextWork.Add(time.Second)
	if !s.ReadMode && idle >= time.Duration(s.Idle)*time.Minute {
		return
	}
	if s.Limit > 0 {
		a.limit.StartDay(now)
		a.limit.Seconds++
		if a.limit.Seconds%60 == 0 {
			a.persistLimit()
		}
	}
	if s.Stats {
		a.streak++
		a.History.Record(now, 0, "work", 1, a.streak)
		if a.streak%60 == 0 {
			a.persistStats()
		}
	}
}
