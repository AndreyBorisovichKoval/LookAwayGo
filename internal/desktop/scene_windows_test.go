package desktop

import (
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"testing"
	"time"
)

func TestGraphicsClock(t *testing.T) {
	r := reminder{k: core.Blink}
	for range 20 {
		r.adjust(42 * time.Millisecond)
	}
	if r.period() != 50 {
		t.Fatal("did not slow down")
	}
	for range 20 {
		r.adjust(8 * time.Millisecond)
	}
	if r.period() != 16 {
		t.Fatal("did not recover")
	}
	r.quality = eyes.Economy
	if r.period() != 50 || renderWidth(2560, r.quality) != 1280 || renderWidth(900, r.quality) != 900 {
		t.Fatal("economy")
	}
	for _, q := range []int{eyes.Adaptive, eyes.High, eyes.Ultra} {
		if renderWidth(3840, q) != 3840 {
			t.Fatal(q)
		}
	}
	r.reduced = true
	if r.period() != 0 {
		t.Fatal("reduced motion")
	}
}
func TestSceneClock(t *testing.T) {
	r := reminder{k: core.Walk, view: core.SceneOnly}
	if r.period() != 16 || r.wantsText() {
		t.Fatal("scene-only")
	}
	r.advanceMotion(time.Second)
	r.paused = true
	r.advanceMotion(5 * time.Second)
	if r.motion != time.Second || r.period() != 0 {
		t.Fatal("pause")
	}
	r.paused = false
	r.advanceMotion(8 * time.Second)
	if r.period() != 0 || r.motion != 8*time.Second {
		t.Fatal("settle")
	}
	r.loop = true
	r.advanceMotion(time.Second)
	if r.period() == 0 || r.motion != 9*time.Second {
		t.Fatal("repeat")
	}
	r.reduced = true
	if r.period() != 0 {
		t.Fatal("reduced")
	}
	r.reduced = false
	r.view = core.TextOnly
	if r.period() != 0 || !r.wantsText() {
		t.Fatal("text only")
	}
	r.view = core.SceneWithText
	r.warning = true
	if r.period() != 0 || r.wantsText() {
		t.Fatal("warning")
	}
}
