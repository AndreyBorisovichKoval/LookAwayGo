// Package desktop contains the Windows-specific host. All HWND and GDI
// resources belong to the message thread.
package desktop

import (
	"fmt"
	"image"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"lookawaygo/internal/ui"
)

// Use the Windows UI language, independent of the regional date format.
func windowsLanguage() string {
	dll := windows.NewLazySystemDLL("kernel32.dll")
	lang, _, _ := dll.NewProc("GetUserDefaultUILanguage").Call()
	if lang == 0 {
		return ""
	}
	var name [85]uint16
	n, _, _ := dll.NewProc("LCIDToLocaleName").Call(lang, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0)
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(name[:])
}

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }

func (r rect) image() image.Rectangle {
	return image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
}

type windowClass struct {
	Size, Style                   uint32
	Proc                          uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	MenuName, ClassName           *uint16
	SmallIcon                     uintptr
}
type message struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	Point   point
	Private uint32
}
type paintStruct struct {
	DC                 uintptr
	Erase              int32
	Rect               rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type bitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, BitCount       uint16
	Compression, ImageSize uint32
	XPels, YPels           int32
	Colors, Important      uint32
}

func bitmap(w, h int) bitmapInfo {
	return bitmapInfo{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
}

var (
	u               = windows.NewLazySystemDLL("user32.dll")
	g               = windows.NewLazySystemDLL("gdi32.dll")
	sh              = windows.NewLazySystemDLL("shell32.dll")
	dpiProc         = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
	darkProc        = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	instance, icon  uintptr
	className       = utf("KovaLAB.LookAwayGo.Settings")
	callback        = windows.NewCallback(windowProc)
	monitorCallback = windows.NewCallback(addScreen)
	taskbarCreated  uintptr
)

func utf(s string) *uint16    { p, _ := windows.UTF16PtrFromString(s); return p }
func bytes(s string) []uint16 { p, _ := windows.UTF16FromString(s); return p }

// Win32 calls are synchronous. Pin argument values for the duration of
// calls that receive output pointers, UTF-16 buffers or bitmap memory.
//
//go:uintptrescapes
func user(name string, a ...uintptr) uintptr { v, _, _ := u.NewProc(name).Call(a...); return v }

//go:uintptrescapes
func gdi(name string, a ...uintptr) uintptr { v, _, _ := g.NewProc(name).Call(a...); return v }

func enableDPI() {
	proc := u.NewProc("SetProcessDpiAwarenessContext")
	if proc.Find() == nil {
		if v, _, _ := proc.Call(^uintptr(3)); v != 0 {
			return
		}
	}
	proc = windows.NewLazySystemDLL("shcore.dll").NewProc("SetProcessDpiAwareness")
	if proc.Find() == nil {
		proc.Call(2)
	}
}
func initClass() error {
	enableDPI()
	instance, _, _ = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	icon = makeIcon(0)
	pauseIcon = makeIcon(0xde9020)
	offIcon = makeIcon(0x667689)
	wc := windowClass{Instance: instance, ClassName: className, Proc: callback, Cursor: user("LoadCursorW", 0, 32512), Icon: icon, SmallIcon: icon}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if user("RegisterClassExW", uintptr(unsafe.Pointer(&wc))) == 0 {
		return fmt.Errorf("RegisterClassExW: %w", windows.GetLastError())
	}
	taskbarCreated = user("RegisterWindowMessageW", uintptr(unsafe.Pointer(utf("TaskbarCreated"))))
	return nil
}
func newWindow(ex, style uintptr, r image.Rectangle) uintptr {
	// Only the settings window is a target for second-instance activation.
	var title *uint16
	if style == settingsStyle {
		title = utf("LookAwayGo")
	}
	return user("CreateWindowExW", ex, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), style,
		uintptr(r.Min.X), uintptr(r.Min.Y), uintptr(r.Dx()), uintptr(r.Dy()), 0, 0, instance, 0)
}
func report(err error) {
	user("MessageBoxW", 0, uintptr(unsafe.Pointer(utf(err.Error()))), uintptr(unsafe.Pointer(utf("LookAwayGo"))), 0x10)
}
func watchSession(h uintptr) {
	p := windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSRegisterSessionNotification")
	if p.Find() == nil {
		p.Call(h, 0)
	}
}

func systemDark() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	v, _, err := key.GetIntegerValue("AppsUseLightTheme")
	return err == nil && v == 0
}
func titleTheme(h uintptr, dark bool) {
	var d int32
	if dark {
		d = 1
	}
	if darkProc.Find() == nil {
		code, _, _ := darkProc.Call(h, 20, uintptr(unsafe.Pointer(&d)), 4)
		if code != 0 {
			darkProc.Call(h, 19, uintptr(unsafe.Pointer(&d)), 4)
		}
	}
}
func monitor(h uintptr) ui.Screen {
	var info struct {
		Size       uint32
		Area, Work rect
		Flags      uint32
		Device     [32]uint16
	}
	info.Size = uint32(unsafe.Sizeof(info))
	if user("GetMonitorInfoW", h, uintptr(unsafe.Pointer(&info))) == 0 {
		w, y := int(user("GetSystemMetrics", 0)), int(user("GetSystemMetrics", 1))
		return ui.Screen{Bounds: image.Rect(0, 0, w, y), Work: image.Rect(0, 0, w, y), DPI: 96}
	}
	var x, y uint32
	if dpiProc.Find() == nil {
		dpiProc.Call(h, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y)))
	}
	name := windows.UTF16ToString(info.Device[:])
	number, _ := strconv.Atoi(strings.TrimPrefix(strings.ToUpper(name), `\\.\DISPLAY`))
	return ui.Screen{Number: number, Bounds: info.Area.image(), Work: info.Work.image(), DPI: max(96, int(x))}
}

// EnumDisplayMonitors runs synchronously on the window thread.
var enumerated []ui.Screen

func addScreen(h, dc, r, data uintptr) uintptr {
	s := monitor(h)
	if !s.Work.Empty() {
		enumerated = append(enumerated, s)
	}
	return 1
}
func screens() []ui.Screen {
	enumerated = nil
	user("EnumDisplayMonitors", 0, 0, monitorCallback, 0)
	if len(enumerated) == 0 {
		return []ui.Screen{monitor(0)}
	}
	for i := range enumerated {
		if enumerated[i].Number != 0 {
			continue
		}
		for candidate := 1; ; candidate++ {
			used := false
			for _, other := range enumerated {
				if other.Number == candidate {
					used = true
					break
				}
			}
			if !used {
				enumerated[i].Number = candidate
				break
			}
		}
	}
	return enumerated
}

type dib struct {
	resize          resizeCache
	dc, handle, old uintptr
	pix             []byte
	w, h            int
}

func newDIB(w, h int) *dib {
	b := bitmap(w, h)
	d := &dib{dc: gdi("CreateCompatibleDC", 0), w: w, h: h}
	var data *byte
	d.handle = gdi("CreateDIBSection", d.dc, uintptr(unsafe.Pointer(&b)), 0, uintptr(unsafe.Pointer(&data)), 0, 0)
	if d.dc == 0 || d.handle == 0 || data == nil {
		d.close()
		return nil
	}
	d.old = gdi("SelectObject", d.dc, d.handle)
	d.pix = unsafe.Slice(data, w*h*4)
	return d
}
func (d *dib) close() {
	if d == nil {
		return
	}
	if d.old != 0 {
		gdi("SelectObject", d.dc, d.old)
	}
	if d.handle != 0 {
		gdi("DeleteObject", d.handle)
	}
	if d.dc != 0 {
		gdi("DeleteDC", d.dc)
	}
	d.pix = nil
}

func (d *dib) copy(im *image.RGBA) { d.copyWithTone(im, nil) }
func (d *dib) copyWithTone(im *image.RGBA, tone *ui.ToneTable) {
	chunks := 1
	if d.w*d.h > 360000 {
		chunks = 6
	}
	var wg sync.WaitGroup
	run := func(j int) {
		for i := j * d.h / chunks * d.w * 4; i < (j+1)*d.h/chunks*d.w*4; i += 4 {
			p := im.Pix[i : i+4]
			q := d.pix[i : i+4]
			if tone == nil {
				q[0], q[1], q[2], q[3] = p[2], p[1], p[0], p[3]
			} else {
				lut := &tone[p[3]]
				q[0], q[1], q[2], q[3] = lut[p[2]], lut[p[1]], lut[p[0]], p[3]
			}
		}
	}
	for j := 1; j < chunks; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); run(j) }()
	}
	run(0)
	wg.Wait()
}
func (d *dib) show(h uintptr, r image.Rectangle, alpha byte) bool {
	origin, size, dst := point{}, point{int32(d.w), int32(d.h)}, point{int32(r.Min.X), int32(r.Min.Y)}
	blend := [4]byte{0, 0, alpha, 1}
	return user("UpdateLayeredWindow", h, 0, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&size)), d.dc,
		uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), 2) != 0
}

// Sample a very small grid of the intended footprint once before the overlay
// is shown. During playback only sample the edges outside it to avoid feedback.
func background(r image.Rectangle, visible, dark bool) (ui.Backdrop, bool) {
	d := newDIB(16, 8)
	if d == nil {
		return ui.Busy, true
	}
	defer d.close()
	dc := user("GetDC", 0)
	if dc == 0 {
		return ui.Busy, true
	}
	defer user("ReleaseDC", 0, dc)
	sample := func(y, srcY, height, srcH int) bool {
		return gdi("StretchBlt", d.dc, 0, uintptr(y), 16, uintptr(height), dc, uintptr(r.Min.X), uintptr(srcY), uintptr(r.Dx()), uintptr(srcH), 0xcc0020) != 0
	}
	if visible {
		if !sample(0, r.Min.Y-5, 4, 4) || !sample(4, r.Max.Y+1, 4, 4) {
			return ui.Busy, true
		}
	} else if !sample(0, r.Min.Y, 8, r.Dy()) {
		return ui.Busy, true
	}
	gdi("GdiFlush")
	var levels [128]int
	sum := 0
	for i := range levels {
		p := d.pix[4*i:]
		levels[i] = (int(p[2])*2126 + int(p[1])*7152 + int(p[0])*722) / 10000
		sum += levels[i]
	}
	clear(d.pix)
	return ui.Detect(levels[:], dark), sum < 140*len(levels)
}

var pauseIcon, offIcon uintptr

func makeIcon(tint int) uintptr {
	c := logoImage()
	if tint != 0 {
		for i := 0; i < len(c.Pix); i += 4 {
			if c.Pix[i] == 4 && c.Pix[i+1] == 126 && c.Pix[i+2] == 113 {
				c.Pix[i] = byte(tint >> 16)
				c.Pix[i+1] = byte(tint >> 8)
				c.Pix[i+2] = byte(tint)
			}
		}
	}
	d := newDIB(40, 40)
	if d == nil {
		return user("LoadIconW", 0, 32512)
	}
	defer d.close()
	d.copy(c)
	gdi("SelectObject", d.dc, d.old)
	d.old = 0
	mask := gdi("CreateBitmap", 40, 40, 1, 1, 0)
	defer gdi("DeleteObject", mask)
	info := struct {
		Icon, X, Y  uint32
		Mask, Color uintptr
	}{1, 0, 0, mask, d.handle}
	h := user("CreateIconIndirect", uintptr(unsafe.Pointer(&info)))
	if h == 0 {
		return user("LoadIconW", 0, 32512)
	}
	return h
}
func drawPanel(h uintptr, d *dib) {
	var ps paintStruct
	dc := user("BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
	if d != nil {
		gdi("BitBlt", dc, 0, 0, uintptr(d.w), uintptr(d.h), d.dc, 0, 0, 0xcc0020)
	}
	user("EndPaint", h, uintptr(unsafe.Pointer(&ps)))
	runtime.KeepAlive(d)
}
