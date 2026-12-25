package desktop

import (
	"image"
	"lookawaygo/internal/ui"
)

func (a *app) hideDisplayLabels() {
	if len(a.displayLabels) == 0 {
		return
	}
	user("KillTimer", a.h, 3)
	labels := a.displayLabels
	a.displayLabels = nil
	for _, h := range labels {
		user("DestroyWindow", h)
	}
}

// Only the user-triggered command shows windows. The native tests exercise
// the same layered surfaces without interrupting the desktop.
func (a *app) identifyDisplays(visible bool) {
	a.hideDisplayLabels()
	a.Displays = screens()
	a.MonitorCount = len(a.Displays)
	for i, s := range a.Displays {
		size := min(int(144*s.Scale()), s.Work.Dx(), s.Work.Dy())
		if size <= 0 {
			continue
		}
		area := ui.Center(s.Work, size, size)
		area = area.Add(image.Pt(0, min(0, s.Work.Min.Y+int(44*s.Scale())-area.Min.Y)))
		buf := newDIB(size, size)
		if buf == nil {
			continue
		}
		h := newWindow(layeredTool|0x20, 0x80000000, area)
		if h != 0 {
			buf.copy(ui.DisplayID(a.fonts, i+1, size))
			if buf.show(h, area, 255) {
				a.displayLabels = append(a.displayLabels, h)
				if visible {
					user("ShowWindow", h, 4)
				}
			} else {
				user("DestroyWindow", h)
			}
		}
		buf.close()
	}
	if len(a.displayLabels) > 0 && user("SetTimer", a.h, 3, 3000, 0) == 0 {
		a.hideDisplayLabels()
	}
	a.invalidate()
}
