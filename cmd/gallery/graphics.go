package main

import (
	"image"
	"image/draw"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

// Render the untoned artwork at fixed scale to check fine contours and
// compare multiple phases without GIF palette or resizing artifacts.
func texturePreviews() {
	var r ui.Renderer
	grid := paint.New(1350, 900, 1)
	grid.Clear(0x172335)
	i := 0
	for _, id := range eyes.IDs() {
		if eyes.Human(id) {
			continue
		}
		im := r.Eyes(id, 448, eyes.Pose{Open: 1}, ui.Dark, eyes.Sculpted, eyes.Adaptive, true)
		draw.Draw(grid.RGBA, im.Bounds().Add(image.Pt(i%3*450, i/3*225)), im, image.Point{}, draw.Over)
		i++
	}
	write("docs/preview/pairs.png", grid.RGBA)

	sheet := paint.New(1280, 1248, 1)
	sheet.Clear(0x172335)
	for x, id := range []string{"aurora", "atlas"} {
		for y, open := range []float64{1, .5, 0} {
			im := r.Eyes(id, 1774, eyes.Pose{Open: open, LookX: 1.5, LookY: 1}, ui.Dark, eyes.Sculpted, eyes.High, true)
			tile := image.Rect(0, 0, 636, 412).Add(image.Pt(x*640+2, y*416+2))
			draw.Draw(sheet.RGBA, tile, im, image.Pt(100, 277), draw.Over)
		}
	}
	write("docs/preview/portrait-details.png", sheet.RGBA)
}

func graphics(t *ui.Type, checks bool) {
	cfg := core.Defaults()
	for _, name := range []string{"graphics", "light", "dark"} {
		p := ui.Panel{Config: cfg, Dark: name == "dark"}
		if name == "graphics" {
			p.Page = "settings"
			p.Section = ui.GraphicsSection
		}
		im, _ := ui.PanelImage(t, p, ui.Wide, 768)
		write("docs/preview/"+name+".png", im)
		if checks && name == "graphics" {
			p.Config.Tajik, p.Portrait, p.Dark = true, true, true
			im, _ = ui.PanelImage(t, p, ui.Narrow, 914)
			write(".cache/graphics-narrow.png", im)
			p.Config.Tajik = false
			im, _ = ui.PanelImage(t, p, ui.Narrow, 914)
			write(".cache/graphics-ru.png", im)
			p.Page = "eyes"
			p.Portrait = false
			p.Config.Graphics = eyes.Classic
			im, _ = ui.PanelImage(t, p, ui.Wide, 768)
			write(".cache/classic.png", im)
		}
	}
	texturePreviews()
	var r ui.Renderer
	full := r.Eyes("lagoon", 1920, eyes.Pose{Open: 1}, ui.Busy, eyes.Sculpted, eyes.High, false)
	write("docs/preview/lagoon-hd.png", full)
	if checks {
		c := paint.New(1260, 2560, 1)
		c.Clear(0x182534)
		for i, id := range []string{"lagoon", "lynx", "aurora", "atlas"} {
			for j, h := range []float64{1, .63, .24, 0} {
				im := r.Eyes(id, 630, eyes.Pose{Open: h, LookX: 2}, ui.Dark, eyes.Sculpted, eyes.Adaptive, true)
				x, y := i%2*630, (i/2*4+j)*320
				if i < 2 {
					draw.Draw(c.RGBA, im.Bounds().Add(image.Pt(x, y)), im, image.Point{}, draw.Over)
				} else {
					eyes.Draw(c, id, float64(x+315), float64(y+157), 630, eyes.Pose{Open: h, LookX: 1.5})
				}

			}
		}
		write(".cache/frames05.png", c.RGBA)
		return
	}
	writeAnimation("docs/preview/depth.gif", 56, 5, func(step, frames int) *image.RGBA {
		c := paint.New(840, 420, 1)
		c.Clear(0x101a2e)
		im := r.Eyes("lagoon", 840, eyes.Timed("lagoon", float64(step)/float64(frames), 2, 100, 2.8), ui.Dark, eyes.Sculpted, eyes.High, true)
		draw.Draw(c.RGBA, c.Bounds(), im, image.Point{}, draw.Over)
		return c.RGBA
	})
}
