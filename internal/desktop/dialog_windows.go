package desktop

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"lookawaygo/internal/media"
	"lookawaygo/internal/ui"
)

type entryDialog struct {
	h, entry       uintptr
	done, accepted bool
}

var prompt *entryDialog

func (a *app) message(title, body string, flags uintptr) uintptr {
	a.modal++
	defer func() { a.modal-- }()
	owner := a.h
	if a.picker != nil {
		owner = a.picker.h
	}
	return user("MessageBoxW", owner, uintptr(unsafe.Pointer(utf(body))), uintptr(unsafe.Pointer(utf(title))), flags)
}
func (a *app) confirm(title string) bool {
	return a.message("LookAwayGo", title, 0x124) == 6
}
func (a *app) fail(err error) {
	if err != nil {
		tr := a.Config.Tr
		msg := err.Error()
		switch err {
		case media.ErrLocal:
			msg = tr("Выберите локальный файл", "Select a local file")
		case media.ErrLarge:
			msg = tr("Файл слишком большой", "File is too large")
		case media.ErrImage:
			msg = tr("GIF / PNG / WebP · ≤ 1024 × 1024, 200 кадров, всего 12 Мп", "GIF / PNG / WebP · ≤ 1024 × 1024, 200 frames, 12 MP total")
		case media.ErrWave:
			msg = tr("WAV PCM 16 бит, моно/стерео, ≤ 10 с", "WAV PCM 16-bit, mono/stereo, ≤ 10 s")
		}
		a.message("LookAwayGo", msg, 0x30)
	}
}
func (a *app) popup(items []string, selected int) int {
	if len(items) == 0 {
		return -1
	}
	a.modal++
	defer func() { a.modal-- }()
	m := user("CreatePopupMenu")
	defer user("DestroyMenu", m)
	for i, item := range items {
		flags := uintptr(0)
		if i == selected {
			flags = 8
		}
		user("AppendMenuW", m, flags, uintptr(i+1), uintptr(unsafe.Pointer(utf(strings.ReplaceAll(item, "&", "&&")))))
	}
	var p point
	user("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	if a.Focus != "" {
		for _, hit := range a.hits {
			if hit.Action == a.Focus {
				p = point{int32(hit.Rect.Min.X + 16), int32(hit.Rect.Max.Y)}
				user("ClientToScreen", a.h, uintptr(unsafe.Pointer(&p)))
				break
			}
		}
	}
	user("SetForegroundWindow", a.h)
	index := user("TrackPopupMenu", m, 0x102, uintptr(p.X), uintptr(p.Y), 0, a.h, 0)
	user("PostMessageW", a.h, 0, 0, 0)
	return int(index) - 1
}
func (a *app) ask(title, value string, multi bool) (string, bool) {
	if prompt != nil {
		return "", false
	}
	a.modal++
	defer func() { a.modal-- }()
	tr := a.Config.Tr
	owner := a.h
	if a.picker != nil {
		owner = a.picker.h
	}
	sc := monitor(user("MonitorFromWindow", owner, 2))
	scale := min(sc.Scale(), float64(sc.Work.Dx())/550, float64(sc.Work.Dy())/440)
	px := func(n int) uintptr { return uintptr(int(float64(n) * scale)) }
	height := 202
	if multi {
		height = 400
	}
	r := ui.Center(sc.Work, int(px(518)), int(px(height)))
	h := user("CreateWindowExW", 0x10009, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(utf(title))), 0x80c80000, uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), owner, 0, instance, 0)
	if h == 0 {
		return "", false
	}
	d := &entryDialog{h: h}
	prompt = d
	defer func() {
		if a.editLoop == nil {
			user("EnableWindow", owner, 1)
		}
		user("DestroyWindow", h)
		prompt = nil
		if a.editLoop == nil {
			user("SetForegroundWindow", owner)
		}
	}()
	font := gdi("CreateFontW", uintptr(-int(px(17))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf("Segoe UI"))))
	defer gdi("DeleteObject", font)
	control := func(class, text string, x, y, w, height int, style, ex, id uintptr) uintptr {
		child := user("CreateWindowExW", ex, uintptr(unsafe.Pointer(utf(class))), uintptr(unsafe.Pointer(utf(text))), style|0x50000000, px(x), px(y), px(w), px(height), h, id, instance, 0)
		user("SendMessageW", child, 0x30, font, 1)
		return child
	}
	control("STATIC", title, 18, 12, 472, 23, 0, 0, 42)
	style := uintptr(0x10080)
	if multi {
		style = 0x211044
	}
	d.entry = control("EDIT", strings.ReplaceAll(strings.ReplaceAll(value, "\r", ""), "\n", "\r\n"), 18, 42, 466, height-168, style, 0x200, 10)
	control("BUTTON", tr("Сохранить", "Save"), 216, height-107, 131, 35, 0x10001, 0, 1)
	control("BUTTON", tr("Отмена", "Cancel"), 353, height-107, 131, 35, 0x10000, 0, 2)
	if d.entry == 0 {
		return "", false
	}
	if a.editLoop != nil {
		a.editLoop(d)
	} else {
		user("EnableWindow", owner, 0)
		user("ShowWindow", h, 5)
		user("SetFocus", d.entry)
		user("SendMessageW", d.entry, 0xb1, 0, ^uintptr(0))
		var msg message
		for !d.done {
			code := int32(user("GetMessageW", uintptr(unsafe.Pointer(&msg)), 0, 0, 0))
			if code <= 0 {
				if code == 0 {
					user("PostQuitMessage", msg.W)
				}
				break
			}
			if msg.ID == 0x100 {
				if msg.W == 27 {
					break
				}
				if msg.W == 13 && msg.Window == d.entry && (!multi || user("GetKeyState", 17)&0x8000 != 0) {
					d.accepted = true
					break
				}
				if msg.W == 65 && user("GetKeyState", 17)&0x8000 != 0 {
					user("SendMessageW", d.entry, 0xb1, 0, ^uintptr(0))
					continue
				}
			}
			if user("IsDialogMessageW", h, uintptr(unsafe.Pointer(&msg))) == 0 {
				user("TranslateMessage", uintptr(unsafe.Pointer(&msg)))
				user("DispatchMessageW", uintptr(unsafe.Pointer(&msg)))
			}
		}
	}
	if !d.accepted {
		return "", false
	}
	buf := make([]uint16, 32768)
	user("GetWindowTextW", d.entry, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.TrimSpace(strings.ReplaceAll(windows.UTF16ToString(buf), "\r", "")), true
}

func (a *app) number(label string, current, low, high int) (int, bool) {
	v, ok := a.ask(fmt.Sprintf("%s  (%d – %d)", label, low, high), strconv.Itoa(current), false)
	if !ok {
		return current, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < low || n > high {
		a.fail(fmt.Errorf("%s %d – %d", a.Config.Tr("Введите число", "Enter a number"), low, high))
		return current, false
	}
	return n, true
}

type openFileName struct {
	Size                           uint32
	Owner, Instance                uintptr
	Filter, CustomFilter           *uint16
	MaxCustom, Index               uint32
	File                           *uint16
	MaxFile                        uint32
	FileTitle                      *uint16
	MaxTitle                       uint32
	Dir, Title                     *uint16
	Flags                          uint32
	Offset, Extension              uint16
	DefExt                         *uint16
	Data, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx             uint32
}

func (a *app) file(title, pattern, defaultName, ext string) string {
	a.modal++
	defer func() { a.modal-- }()
	filter := utf16.Encode([]rune(pattern + "\x00" + pattern + "\x00\x00"))
	data := make([]uint16, 32768)
	copy(data, bytes(defaultName))
	f := openFileName{Owner: a.h, Filter: &filter[0], Index: 1, File: &data[0], MaxFile: uint32(len(data)), Title: utf(title), DefExt: utf(ext), Flags: 0x80000 | 0x800 | 8 | 4}
	f.Size = uint32(unsafe.Sizeof(f))
	proc := "GetOpenFileNameW"
	if defaultName != "" {
		proc = "GetSaveFileNameW"
		f.Flags |= 2
	} else {
		f.Flags |= 0x1000
	}
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc(proc).Call(uintptr(unsafe.Pointer(&f)))
	if ok == 0 {
		if code, _, _ := dll.NewProc("CommDlgExtendedError").Call(); code != 0 {
			a.fail(fmt.Errorf(a.Config.Tr("Ошибка окна выбора файла 0x%x", "File dialog error 0x%x"), code))
		}
		return ""
	}
	return windows.UTF16ToString(data)
}

func dialogProc(d *entryDialog, h, msg, w, l uintptr) uintptr {
	switch msg {
	case 0x10:
		d.done = true
		return 0
	case 0x111:
		switch w & 0xffff {
		case 1:
			d.done = true
			d.accepted = true
		case 2:
			d.done = true
		}
		return 0
	case 0x14:
		var r rect
		user("GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		user("FillRect", w, uintptr(unsafe.Pointer(&r)), user("GetSysColorBrush", 15))
		return 1
	}
	return user("DefWindowProcW", h, msg, w, l)
}
