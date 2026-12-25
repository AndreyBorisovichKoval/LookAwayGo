package desktop

import (
	"fmt"
	"lookawaygo/internal/core"
	"time"
	"unsafe"
)

const trayMessage = 0x8001

type notifyData struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

func (a *app) tray(command uintptr) bool {
	n := notifyData{Window: a.h, ID: 1, Flags: 7, Callback: trayMessage, Icon: icon}
	if a.plan.Paused() {
		n.Icon = pauseIcon
	} else if a.Config.Muted(time.Now()) || !a.Config.InHours(time.Now()) {
		n.Icon = offIcon
	}
	n.Size = uint32(unsafe.Sizeof(n))
	text := "LookAwayGo  •  " + a.status()
	copy(n.Tip[:], bytes(text))
	v, _, _ := sh.NewProc("Shell_NotifyIconW").Call(command, uintptr(unsafe.Pointer(&n)))
	return v != 0
}
func (a *app) status() string {
	s := a.Config
	tr := s.Tr
	now := time.Now()
	if r := a.running; r != nil {
		if r.daily {
			return tr("Дневной лимит", "Daily limit")
		}
		if r.demo {
			return tr("Проба · ", "Test · ") + s.Label(r.k)
		}
		if r.warning {
			return tr("Скоро · ", "Coming up · ") + s.Label(r.k)
		}
		return s.Label(r.k)
	}
	if s.Muted(now) {
		return tr("Отключено", "Disabled")
	}
	if a.plan.Paused() {
		if a.plan.ResumeAt.IsZero() {
			return tr("Приостановлено", "Paused")
		}
		return tr("Пауза до ", "Paused until ") + a.plan.ResumeAt.Format("15:04")
	}
	if !s.InHours(now) {
		return s.OutsideLabel(now)
	}
	left := func(k core.Kind) string {
		if !s.Enabled(k, now) {
			return "–"
		}
		return core.Clock(time.Until(a.plan.Due[k]))
	}
	return fmt.Sprintf(tr("Моргание %s · Вдаль %s · Ходьба %s", "Blink %s · Distance %s · Walk %s"), left(0), left(1), left(2))
}
func (a *app) menu() {
	tr := a.Config.Tr
	labels, actions := []string{}, []string{}
	item := func(label, action string) { labels = append(labels, label); actions = append(actions, action) }
	item(a.status(), "show")
	if a.running != nil {
		if a.running.demo {
			item(tr("Завершить пробу", "Close test"), "later")
		} else {
			item(fmt.Sprintf(tr("Отложить на %d мин", "Snooze for %d min"), a.Config.Snooze), "later")
			item(tr("Другая отсрочка…", "Other snooze…"), "more")
		}
	}
	item(tr("Открыть настройки", "Open settings"), "show")
	if a.running == nil {
		if !a.plan.Paused() {
			for k := core.Kind(0); k < a.Config.N(); k++ {
				if a.Config.Enabled(k, time.Now()) {
					item(a.Config.Label(k)+tr(" сейчас", " now"), fmt.Sprintf("start:%d", k))
				}
			}
		}
		item(tr("Проверить глаза", "Test eyes"), "preview")
	}
	if a.plan.Paused() {
		item(tr("Возобновить", "Resume"), "pause")
	} else {
		for _, m := range []int{15, 30, 60} {
			item(fmt.Sprintf(tr("Пауза на %d мин", "Pause for %d min"), m), fmt.Sprintf("pause:%d", m))
		}
	}
	item(tr("Режим «Занят»…", "Busy mode…"), "busy")
	item(tr("Профили…", "Profiles…"), "profiles")
	if a.Config.ReadMode {
		item(tr("Выключить чтение", "End reading mode"), "read")
	} else {
		item(tr("Режим чтения", "Reading mode"), "read")
	}
	if a.Config.Quiet {
		item(tr("Вернуть звук", "Unmute"), "mute")
	} else {
		item(tr("Без звука", "Mute"), "mute")
	}
	item(tr("Статистика", "Statistics"), "stats")
	item(tr("Сбросить отсчёт", "Reset countdowns"), "restart")
	item(tr("Выход", "Exit"), "quit")
	a.Focus = ""
	i := a.popup(labels, -1)
	if i < 0 {
		return
	}
	switch actions[i] {
	case "more":
		a.respond("more")
	case "read":
		s := a.Config
		s.ReadMode = !s.ReadMode
		a.save(s)
		a.invalidate()
	case "mute":
		s := a.Config
		s.Quiet = !s.Quiet
		a.save(s)
		a.invalidate()
	case "stats":
		a.action("stats")
		a.action("show")
	case "restart":
		a.cancel()
		a.plan.Reset(time.Now(), a.Config)
		a.tray(1)
		a.invalidate()
	default:
		a.action(actions[i])
	}
}
