package main

import (
	"fmt"
	"image"
	"image/draw"
	"lookawaygo/internal/core"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

func breakPreviews(t *ui.Type, check bool) {
	cfg := core.Defaults()
	for _, name := range []string{"scenes", "tajik", "scenes-dark"} {
		p := ui.Panel{Config: cfg, Page: "settings", Section: ui.SceneSection, Dark: name == "scenes-dark"}
		if name == "tajik" {
			p.Config.Tajik = true
			p.Page = "home"
		}
		im, _ := ui.PanelImage(t, p, ui.Wide, 768)
		write("docs/preview/"+name+".png", im)
	}
	frame := func(k core.Kind, s core.Settings, seconds float64, night bool, width int) *image.RGBA {
		total := s.At(k).Seconds
		im, _ := ui.NoticeImage(t, ui.Notice{Kind: k, Mode: s.BreakView(k), Title: s.Label(k), Text: s.Prompts(k)[0], Level: s.At(k).Level, Seconds: total - int(seconds), Total: total, Dark: night, Motion: seconds}, s, width)
		return im
	}
	for i, k := range []core.Kind{core.Far, core.Walk} {
		name := []string{"distance", "walk"}[i]
		write("docs/preview/"+name+".png", frame(k, cfg, 0, i == 1, 680))
		if check {
			s := cfg
			s.Tajik = true
			write(".cache/"+name+"-tg.png", frame(k, s, 0, i == 0, 500))
			s.FarView, s.WalkView = core.SceneOnly, core.SceneOnly
			write(".cache/"+name+"-solo.png", frame(k, s, 2.25, i == 0, 500))
		}
	}
	if check {
		for _, page := range []string{"settings", "eyes", "timers", "stats", "home"} {
			n := 1
			if page == "settings" {
				n = len(ui.Sections(cfg))
			}
			if page == "timers" {
				n = 2
			}
			for j := range n {
				p := ui.Panel{Config: cfg, Portrait: true, Page: page, Section: j, Selected: core.Walk}
				p.Config.Tajik = true
				im, _ := ui.PanelImage(t, p, ui.Narrow, 914)
				write(fmt.Sprintf(".cache/tg-%s%d.png", page, j), im)
			}
		}
	}
	if check {
		return
	}
	writeAnimation("docs/preview/breaks.gif", 100, 8, func(step, frames int) *image.RGBA {
		c := paint.New(1048, 458, 1)
		c.Clear(0xcbd5df)
		for i, k := range []core.Kind{core.Far, core.Walk} {
			im := frame(k, cfg, float64(step)*8/float64(frames), i == 1, 500)
			draw.Draw(c.RGBA, im.Bounds().Add(image.Pt(16+516*i, 16)), im, image.Point{}, draw.Over)
		}
		return c.RGBA
	})
}
