package desktop

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"lookawaygo/internal/core"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func autoStart() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue("LookAwayGo")
	return v != "" && err == nil
}
func changeStart(on bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		return k.DeleteValue("LookAwayGo")
	}
	return k.SetStringValue("LookAwayGo", `"`+exe+`" --tray`)
}
func highContrast() bool {
	var hc struct {
		Size, Flags uint32
		Name        uintptr
	}
	hc.Size = uint32(unsafe.Sizeof(hc))
	return user("SystemParametersInfoW", 66, uintptr(hc.Size), uintptr(unsafe.Pointer(&hc)), 0) != 0 && hc.Flags&1 != 0
}
func cursor() image.Point {
	var p point
	user("GetCursorPos", uintptr(unsafe.Pointer(&p)))
	return image.Pt(int(p.X), int(p.Y))
}

var tickCount = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount")

func idleTime() time.Duration {
	info := [2]uint32{8, 0}
	if user("GetLastInputInfo", uintptr(unsafe.Pointer(&info))) == 0 {
		return 0
	}
	ticks, _, _ := tickCount.Call()
	return time.Duration(uint32(ticks)-info[1]) * time.Millisecond
}
func foregroundName(h uintptr) string {
	var pid uint32
	user("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
	proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(proc)
	var b [1024]uint16
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(proc, 0, &b[0], &n) != nil {
		return ""
	}
	return strings.ToLower(filepath.Base(windows.UTF16ToString(b[:n])))
}
func (a *app) policy() int {
	h := user("GetForegroundWindow")
	if h == 0 || h == a.h {
		return core.Allow
	}
	var state int32
	sh.NewProc("SHQueryUserNotificationState").Call(uintptr(unsafe.Pointer(&state)))
	var r rect
	full := false
	if user("GetWindowRect", h, uintptr(unsafe.Pointer(&r))) != 0 && h != user("GetShellWindow") {
		var name [64]uint16
		user("GetClassNameW", h, uintptr(unsafe.Pointer(&name[0])), 64)
		class := windows.UTF16ToString(name[:])
		if class != "WorkerW" && class != "Progman" && class != "Shell_TrayWnd" {
			full = monitor(user("MonitorFromWindow", h, 2)).Bounds.In(r.image())
		}
	}
	exe := ""
	if len(a.Config.Rules) > 0 {
		exe = foregroundName(h)
	}
	return a.Config.Policy(exe, full || state == 3 || state == 7, state == 2 || state == 4)
}
func (a *app) openFolder() {
	path := filepath.Dir(a.configPath)
	if err := os.MkdirAll(path, 0700); err != nil {
		a.fail(err)
		return
	}
	sh.NewProc("ShellExecuteW").Call(a.h, uintptr(unsafe.Pointer(utf("open"))), uintptr(unsafe.Pointer(utf(path))), 0, 0, 1)
}
