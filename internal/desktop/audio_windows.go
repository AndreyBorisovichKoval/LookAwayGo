package desktop

import (
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
	"lookawaygo/internal/core"
	"lookawaygo/internal/media"
)

var playSound = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")

func (a *app) play(end, demo bool) {
	s := a.Config
	if s.Quiet || s.Volume == 0 {
		if demo {
			a.Note = s.Tr("Звук отключён", "Audio muted")
		}
		return
	}
	id := s.Melody
	if id == 0 {
		value, bag := a.mix.Sounds.Pick([]string{"1", "2", "3"})
		id, _ = strconv.Atoi(value)
		if !demo {
			a.mix.Sounds = bag
			a.persistMix()
		}
	}
	var data []byte
	if id == 4 {
		var err error
		data, err = media.Wave(s.CustomSound, s.Volume)
		if err != nil && demo {
			a.fail(err)
			return
		}
	}
	if data == nil {
		data = media.Tone((id-1)%3, s.Volume, end)
	}
	go func() { playSound.Call(uintptr(unsafe.Pointer(&data[0])), 0, 6) }()
}
func (a *app) persistMix() {
	if err := core.Save(a.path("shuffle.json"), a.mix); err != nil {
		a.Note = a.Config.Tr("Очередь не записана", "Could not save shuffle")
	}
}
