package main

import (
	"image"
	"image/color"
	"image/draw"
	"time"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

func visibilityPreviews(t *ui.Type) {
	cfg := core.Defaults()
	p := ui.Panel{Config: cfg, Page: "settings", Section: ui.VisibilitySection, Now: time.Date(2026, 12, 24, 11, 0, 0, 0, time.Local)}
	save := func(name string) {
		w, h := ui.Dimensions(p.Portrait)
		im, _ := ui.PanelImage(t, p, w, h)
		write(name+".png", im)
	}
	save("docs/preview/visibility")
	p.Now = p.Now.Add(12 * time.Hour)
	p.Dark = true
	save("docs/preview/visibility-night")
	p.Portrait = true
	p.Config.Tajik = true
	save(".cache/visibility-tg")
	p.Config.Tajik = false
	p.Config.AutoOpacity = false
	p.Config.Alpha = 55
	save(".cache/visibility-manual")
	p.Config.EN, p.Dark = true, false
	save(".cache/visibility-en")
	p.Config.EN, p.Config.Tajik, p.Section = false, true, 1
	save(".cache/visibility-link")

	var r ui.Renderer
	writeAnimation("docs/preview/delicate.gif", 60, 5, func(step, frames int) *image.RGBA {
		elapsed := time.Duration(step) * 50 * time.Millisecond
		pose := eyes.Timed("lagoon", float64(step)/float64(frames), 2, cfg.Speed, 3)
		c := paint.New(720, 360, 1)
		c.Clear(0x111c2e)
		src := r.Eyes("lagoon", 720, pose, ui.Dark, cfg.Graphics, cfg.Quality, true)
		// Do not tone-map the renderer's reusable frame twice.
		im := image.NewRGBA(src.Bounds())
		copy(im.Pix, src.Pix)
		ui.EyeTone(cfg, false).Apply(im)
		alpha := byte(cfg.EyeFade(elapsed, 3*time.Second)*float64(ui.EyeOpacity(cfg, ui.Dark))*255/100 + .5)
		draw.DrawMask(c.RGBA, c.Bounds(), im, image.Point{}, image.NewUniform(color.Alpha{A: alpha}), image.Point{}, draw.Over)
		if step == frames/3 {
			write("docs/preview/delicate.png", c.RGBA)
		}
		return c.RGBA
	})
}
