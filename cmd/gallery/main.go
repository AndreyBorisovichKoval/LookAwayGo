// Command gallery renders the same procedural drawings as the desktop app.
package main

import (
	"fmt"
	"image"
	"image/png"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
	"os"
)

func write(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	if err = png.Encode(f, img); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
func main() {
	if err := os.MkdirAll("docs/preview", 0755); err != nil {
		panic(err)
	}
	t := ui.NewType()
	if len(os.Args) > 1 && os.Args[1] == "languages" {
		if err := os.MkdirAll(".cache", 0755); err != nil {
			panic(err)
		}
		for i := range core.Languages {
			p := ui.Panel{Page: "settings", Config: core.Defaults(), Portrait: true, Dark: i%2 == 0, MonitorCount: 2}
			p.Config.SetLanguage(i)
			for _, section := range []int{0, 8, ui.VisibilitySection} {
				p.Section = section
				im, _ := ui.PanelImage(t, p, ui.Narrow, 914)
				write(fmt.Sprintf(".cache/language-%d-%d.png", i, section), im)
			}
		}
		write(".cache/display-id.png", ui.DisplayID(t, 2, 180))
		return
	}
	if len(os.Args) == 1 || os.Args[1] == "visibility" {
		visibilityPreviews(t)
		if len(os.Args) > 1 {
			return
		}
	}
	weekPreviews(t)
	if len(os.Args) > 1 && os.Args[1] == "week" {
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "scenes" {
		breakPreviews(t, true)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "graphics" {
		graphics(t, true)
		return
	}
	graphics(t, false)
	breakPreviews(t, false)
	displays := []ui.Screen{{Number: 1, Bounds: image.Rect(0, 0, 2560, 1440)}, {Number: 2, Bounds: image.Rect(2560, 0, 5120, 1440)}}
	for _, page := range []string{"home", "timers", "settings", "stats"} {
		p := ui.Panel{Config: core.Defaults(), Page: page, Dark: page == "settings", Section: 0, MonitorCount: 2, Displays: displays}
		im, _ := ui.PanelImage(t, p, ui.Wide, 768)
		write("docs/preview/"+page+".png", im)
	}
	contrasts()
	for key, p := range map[string]ui.Panel{
		"timing":    {Page: "timers", Section: 1},
		"animation": {Page: "settings", Section: 1, Dark: true},

		"about": {Page: "settings", Section: 8},
	} {
		p.Config = core.Defaults()
		p.Displays = displays
		if key == "animation" {
			p.Config.Monitor = 4
			p.Config.DisplayNumber = 2
		}
		im, _ := ui.PanelImage(t, p, ui.Wide, 768)
		write("docs/preview/"+key+".png", im)
		if len(os.Args) > 1 {
			p.Portrait = true
			im, _ = ui.PanelImage(t, p, ui.Narrow, 914)
			write(".cache/narrow-"+key+".png", im)
		}
	}
	for _, id := range []string{"aurora", "atlas"} {
		im := eyes.Image(id, 1774, eyes.Pose{Open: 1})
		write("docs/preview/"+id+".png", im)
	}
	if len(os.Args) > 1 {
		c := paint.New(1280, 1220, 1)
		c.Clear(0x142236)
		for i, id := range []string{"aurora", "atlas"} {
			for j, amount := range []float64{1, .7, .35, 0} {
				eyes.Draw(c, id, 320+float64(i)*640, float64(j)*305+152, 626, eyes.Pose{Open: amount, LookX: 1.5, LookY: 1})
			}
		}
		write(".cache/phases.png", c.RGBA)
	}
	animate(t)
	if len(os.Args) > 1 && os.Args[1] == "check" {
		if err := os.MkdirAll(".cache", 0755); err != nil {
			panic(err)
		}
		p := ui.Panel{Config: core.Defaults(), Timers: true, Portrait: true, Dark: true}
		im, _ := ui.PanelImage(t, p, ui.Narrow, 914)
		write(".cache/narrow.png", im)
		c := paint.New(1200, 800, 1)
		c.Clear(0xffffff)
		for i, s := range eyes.Catalog {
			x, y := float64(i%4)*300, float64(i/4)*200
			c.Rect(x+4, y+4, 292, 192, 24, s.Tint)
			eyes.Draw(c, s.ID, x+150, y+100, 250, eyes.Pose{Open: 0})
		}
		write(".cache/closed.png", c.RGBA)
		for _, k := range []core.Kind{core.Far, core.Walk} {
			im, _ := ui.Card(t, k, 18, 20, 5, 500, false)
			write(fmt.Sprintf(".cache/card%d.png", k), im)
		}
	}
}
