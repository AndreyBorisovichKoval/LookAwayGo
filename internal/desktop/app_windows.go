package desktop

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"lookawaygo/internal/core"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

const (
	settingsStyle = 0x00ca0000 // caption, system menu, minimize
	rearrange     = 0x8002
)

type app struct {
	displayLabels         []uintptr
	picker                *pickerWindow
	pickLoop              func(*pickerWindow)
	drag                  *sliderDrag
	editLoop              func(*entryDialog)
	mix                   core.MixState
	modal, streak         int
	limit                 core.LimitState
	nextRefresh, nextWork time.Time
	outside               bool
	overlayPressed        string

	ui.Panel
	h                                    uintptr
	fonts                                *ui.Type
	hits                                 []ui.Hit
	surface                              *dib
	plan                                 core.Schedule
	bag                                  core.Bag
	configPath, statePath                string
	running                              *reminder
	nextTip                              time.Time
	pressed                              string
	locked, sleeping, arranging, pending bool
}

var host *app

func logoImage() *image.RGBA {
	c := paint.New(40, 40, 1)
	ui.Logo(c)
	return c.RGBA
}

func Run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := run(); err != nil {
		report(err)
	}
}
func run() error {
	lock, err := windows.CreateMutex(nil, false, utf(`Local\KovaLAB.LookAwayGo`))
	if lock != 0 {
		defer windows.CloseHandle(lock)
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if h := user("FindWindowW", uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf("LookAwayGo")))); h != 0 {
			user("PostMessageW", h, 0x8003, 0, 0)
		}
		return nil
	}
	if err != nil {
		return err
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "LookAwayGo")
	if exe, e := os.Executable(); e == nil {
		if _, e = os.Stat(filepath.Join(filepath.Dir(exe), "config.json")); e == nil {
			dir = filepath.Dir(exe)
		}
	}
	a := &app{configPath: filepath.Join(dir, "config.json"), statePath: filepath.Join(dir, "state.json"), fonts: ui.NewType()}
	a.Config = core.Defaults()
	a.Config.SetLanguage(core.LocaleForWindows(windowsLanguage()))
	if err := core.Read(a.configPath, &a.Config); err != nil {
		return err
	}
	if err := a.Config.Validate(); err != nil {
		return fmt.Errorf("%s — %w", a.configPath, err)
	}
	if err := core.Read(a.statePath, &a.bag); err != nil {
		a.bag = core.Bag{}
		a.Note = a.Config.Tr("Очередь начата заново", "Shuffle restarted")
	}
	a.History = core.Stats{}
	if err := core.Read(a.path("stats.json"), &a.History); err != nil || a.History == nil {
		a.History = core.Stats{}
	}
	_ = core.Read(a.path("shuffle.json"), &a.mix)
	_ = core.Read(a.path("limit.json"), &a.limit)
	defer func() {
		if a.Config.Stats {
			a.persistStats()
		}
		a.persistLimit()
	}()
	if err := initClass(); err != nil {
		return err
	}
	host = a
	a.Page = "home"
	a.Startup = autoStart()
	a.Dark = systemDark()
	a.h = newWindow(0, settingsStyle, image.Rect(0, 0, 400, 300))
	if a.h == 0 {
		return fmt.Errorf("CreateWindowExW: %w", windows.GetLastError())
	}
	a.arrange(true)
	a.refreshStyle()
	titleTheme(a.h, a.Dark)
	a.plan.Reset(time.Now(), a.Config)
	if !a.tray(0) {
		return errors.New(a.Config.Tr("Не удалось добавить значок LookAwayGo в область уведомлений", "Could not add the tray icon"))
	}
	defer a.tray(2)
	user("SetTimer", a.h, 1, 500, 0)
	watchSession(a.h)
	if !slices.Contains(os.Args, "--tray") {
		user("ShowWindow", a.h, 5)
	}
	var msg message
	for {
		v := int32(user("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
		if v == 0 {
			break
		}
		if v < 0 {
			return errors.New(a.Config.Tr("Ошибка очереди сообщений Windows", "Windows message queue error"))
		}
		user("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
		user("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
	}
	if a.running != nil {
		a.running.close()
	}
	a.hideDisplayLabels()
	a.surface.close()
	return nil
}
func (a *app) invalidate() {
	if a.h != 0 {
		user("InvalidateRect", a.h, 0, 0)
	}
}
func (a *app) render() {
	var r rect
	user("GetClientRect", a.h, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.Right), int(r.Bottom)
	if w > 0 && h > 0 {
		if a.surface == nil || w != a.surface.w || h != a.surface.h {
			a.surface.close()
			a.surface = newDIB(w, h)
		}
		if a.surface != nil {
			a.Plan = a.plan
			a.Now = time.Now()
			a.Running = ""
			if a.running != nil {
				a.Running = a.status()
			} else if !a.Config.InHours(a.Now) {
				a.Running = a.Config.OutsideLabel(a.Now)
			}
			panel := a.Panel
			if a.drag != nil {
				panel.Config = a.drag.preview
			}
			im, hits := ui.PanelImage(a.fonts, panel, w, h)
			a.hits = hits
			a.surface.copy(im)
		}
	}
	drawPanel(a.h, a.surface)
}
func (a *app) arrange(center bool) {
	if a.arranging {
		return
	}
	a.arranging = true
	defer func() { a.arranging = false }()
	mon := user("MonitorFromWindow", a.h, 2)
	s := monitor(mon)
	a.Displays = screens()
	a.MonitorCount = len(a.Displays)
	client, portrait := s.Panel(a.Config.Scale)
	a.Portrait = portrait
	r := rect{Right: int32(client.Dx()), Bottom: int32(client.Dy())}
	proc := u.NewProc("AdjustWindowRectExForDpi")
	if proc.Find() == nil {
		proc.Call(uintptr(unsafe.Pointer(&r)), settingsStyle, 0, 0, uintptr(s.DPI))
	} else {
		user("AdjustWindowRectEx", uintptr(unsafe.Pointer(&r)), settingsStyle, 0, 0)
	}
	size := r.image().Size()
	target := ui.Center(s.Work, size.X, size.Y)
	if !center {
		var now rect
		user("GetWindowRect", a.h, uintptr(unsafe.Pointer(&now)))
		pos := now.image().Min
		pos.X = max(s.Work.Min.X, min(pos.X, s.Work.Max.X-target.Dx()))
		pos.Y = max(s.Work.Min.Y, min(pos.Y, s.Work.Max.Y-target.Dy()))
		target = target.Add(pos.Sub(target.Min))
	}
	user("SetWindowPos", a.h, 0, uintptr(target.Min.X), uintptr(target.Min.Y), uintptr(target.Dx()), uintptr(target.Dy()), 0x14)
	a.invalidate()
}
func (a *app) reflow() {
	if a.pending || a.arranging {
		return
	}
	a.pending = true
	user("PostMessageW", a.h, rearrange, 0, 0)
}

func (a *app) refreshStyle() {
	high := highContrast()
	dark := a.Config.Theme >= 2 || a.Config.Theme == 0 && systemDark() || high
	if a.Dark != dark || a.Contrast != high {
		a.Contrast = high
		a.Dark = dark
		titleTheme(a.h, dark)
		a.invalidate()
		if a.running != nil {
			a.running.remaining = -1
		}
	}
}

func (a *app) key(key uintptr) {
	if a.sliderKey(key) {
		return
	}
	switch key {
	case 112:
		a.help()
	case 117:
		a.accessible()
	case 32:
		if a.running != nil {
			a.respond("wait")
			return
		}
		a.action(a.Focus)
	case 9, 37, 38, 39, 40:
		if len(a.hits) == 0 {
			return
		}
		i := slices.IndexFunc(a.hits, func(h ui.Hit) bool { return h.Action == a.Focus })
		step := 1
		if key == 37 || key == 38 || key == 9 && user("GetKeyState", 16)&0x8000 != 0 {
			step = -1
		}
		if i < 0 && step < 0 {
			i = 0
		}
		a.Focus = a.hits[(i+step+len(a.hits))%len(a.hits)].Action
		a.invalidate()
	case 13:
		a.action(a.Focus)
	case 27:
		if a.running != nil {
			a.action("later")
		} else {
			a.action("hide")
		}
	}
}

// Lock and suspend notifications can overlap. Wait for both conditions
// to clear before restarting ordinary timers and refreshing the tray.
func (a *app) sessionChanged(locked, sleeping bool) {
	wasAway := a.locked || a.sleeping
	a.locked, a.sleeping = locked, sleeping
	if wasAway == (locked || sleeping) {
		return
	}
	if locked || sleeping {
		a.cancel()
		return
	}
	a.plan.Return(time.Now(), a.Config)
	a.Paused = a.plan.Paused()
	a.tray(1)
	a.reflow()
}

func windowProc(h, msg, w, l uintptr) uintptr {
	a := host
	if a == nil || a.h == 0 {
		return user("DefWindowProcW", h, msg, w, l)
	}
	p := image.Pt(int(int16(l)), int(int16(l>>16)))
	if prompt != nil && h == prompt.h {
		return dialogProc(prompt, h, msg, w, l)
	}
	if d := a.picker; d != nil && h == d.h {
		return d.proc(msg, w, l, p)
	}
	if h != a.h {
		if r := a.running; r != nil {
			target := r.target(h, p)
			if msg == 0x200 && target != "" {
				user("SetCursor", user("LoadCursorW", 0, 32649))
			}
			if msg == 0x201 {
				a.overlayPressed = target
			}
			if msg == 0x202 && target != "" && target == a.overlayPressed {
				a.overlayPressed = ""
				a.respond(target)
				return 0
			}
			if msg == 0x10 {
				a.finish(true)
				return 0
			}
		}
		return user("DefWindowProcW", h, msg, w, l)
	}

	switch msg {
	case 0xf:
		a.render()
	case 0x14:
		return 1
	case 0x10:
		a.action("hide")
	case 0x5:
		if w == 1 {
			a.action("hide")
		}
	case 0x201:
		// Remember the pressed control so releasing a drag never activates another.
		a.pressed = ui.HitTest(a.hits, p)
		a.beginDrag(p.X)
	case 0x215, 0x1f:
		a.endDrag(false)
	case 0x200:
		if a.drag != nil {
			a.moveDrag(p.X)
			return 0
		}
		hover := ui.HitTest(a.hits, p)
		if hover != "" {
			user("SetCursor", user("LoadCursorW", 0, 32649))
		}
		if hover != a.Hover {
			a.Hover = hover
			a.invalidate()
		}
	case 0x202:
		if a.drag != nil {
			a.moveDrag(p.X)
			a.endDrag(true)
			return 0
		}
		a.Focus = ""
		if target := ui.HitTest(a.hits, p); target == a.pressed {
			a.action(target)
		}
		a.pressed = ""
	case 0x100:
		a.key(w)
	case 0x312:
		if a.running != nil {
			a.action("later")
		}
	case 0x113:
		if w == 3 {
			a.hideDisplayLabels()
			return 0
		}
		a.tick(time.Now())
	case 0x1a, 0x31a:
		a.refreshStyle()
		if msg == 0x1a {
			a.reflow()
		}
	case 0x7e, 0x2e0, 0x232:
		if msg == 0x7e {
			a.hideDisplayLabels()
		}
		a.reflow()
	case rearrange:
		a.pending = false
		a.arrange(false)
		if r := a.running; r != nil {
			r.close()
			a.createOverlays()
			a.frame(time.Now())
			r.show()
		}

	case 0x2b1: // WM_WTSSESSION_CHANGE
		if w == 7 || w == 8 {
			a.sessionChanged(w == 7, a.sleeping)
		}
	case 0x218: // WM_POWERBROADCAST
		switch w {
		case 4:
			a.sessionChanged(a.locked, true)
		case 7, 18:
			a.sessionChanged(a.locked, false)
		}
		return 1
	case 0x8003:
		a.action("show")
	case trayMessage:
		if a.picker != nil {
			user("SetForegroundWindow", a.picker.h)
			return 0
		}
		if l == 0x202 {
			a.action("show")
		} else if l == 0x205 {
			a.menu()
		}
	default:
		if msg == taskbarCreated {
			a.tray(0)
			return 0
		}
		return user("DefWindowProcW", h, msg, w, l)
	}
	return 0
}
