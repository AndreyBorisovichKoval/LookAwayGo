package ui

import (
	"image"
	"lookawaygo/internal/core"
	"testing"
)

func TestLevels(t *testing.T) {
	fonts := NewType()
	for _, english := range []bool{true, false} {
		s := core.Defaults()
		s.EN = english
		for level := range 4 {
			for _, n := range []Notice{{Level: level}, {Level: level, Warning: true}, {Level: level, Confirm: true}, {Level: level, Daily: true}, {Level: level, Watching: true}} {
				im, hits := NoticeImage(fonts, n, s, 475)
				var later, more, skip bool
				for _, h := range hits {
					if !h.Rect.In(im.Bounds()) {
						t.Fatal(h)
					}
					switch h.Action {
					case "later":
						later = true
					case "more":
						more = true
					case "skip":
						skip = true
					}
				}
				if !later || !more || level >= 2 && skip {
					t.Fatal(n, hits)
				}
			}
		}
	}
}
func TestPlacement(t *testing.T) {
	for _, area := range []image.Rectangle{image.Rect(-1920, 0, 0, 1050), image.Rect(600, 0, 1460, 1920), image.Rect(0, 0, 800, 540)} {
		s := Screen{Work: area, DPI: 168}
		for pos := range 12 {
			for _, cursor := range []image.Point{area.Min, area.Max, image.Pt(960, 500)} {
				rect := s.Place(s.Eyes(480), pos, 100, 95, cursor)
				if rect.Empty() || !rect.In(area) {
					t.Fatal(rect)
				}
			}
		}
	}
}
func TestNavigation(t *testing.T) {
	fonts := NewType()
	for _, portrait := range []bool{true, false} {
		w, h := Dimensions(portrait)
		for _, page := range []string{"home", "timers", "settings", "stats", "eyes"} {
			p := Panel{Page: page, Config: core.Defaults(), Portrait: portrait, MonitorCount: 2}
			n := 1
			if page == "settings" {
				n = len(Sections(p.Config))
			} else if page == "timers" {
				n = 2
			}
			for i := range n {
				p.Section = i
				p.Config.EN = portrait
				im, hits := PanelImage(fonts, p, w, h)
				for _, hit := range hits {
					if !hit.Rect.In(im.Bounds()) || HitTest(hits, hit.Rect.Min.Add(hit.Rect.Max).Div(2)) != hit.Action {
						t.Fatal(page, i, hit)
					}
				}
			}
		}
	}
}
