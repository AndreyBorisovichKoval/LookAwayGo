package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"
	"os"
	"sort"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

// Build a shared palette from the artwork, preserving exact card colors and
// frequent ink shades. The GIF is documentation only. The EXE draws the original layers.
func paletteFor(im *image.RGBA, shift uint) color.Palette {
	type bin struct {
		key, n int
		col    color.RGBA
	}
	bins := map[int]*bin{}
	for i := 0; i < len(im.Pix); i += 4 {
		p := im.Pix[i : i+4]
		k := int(p[0]>>shift)<<16 | int(p[1]>>shift)<<8 | int(p[2]>>shift)
		if bins[k] == nil {
			bins[k] = &bin{key: k, col: color.RGBA{p[0], p[1], p[2], 255}}
		}
		bins[k].n++
	}
	var sorted []*bin
	for _, b := range bins {
		sorted = append(sorted, b)
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].n == sorted[j].n {
			return sorted[i].key < sorted[j].key
		}
		return sorted[i].n > sorted[j].n
	})
	pal := color.Palette{color.Transparent, color.White, paint.Color(0xf7f9fc), paint.Color(0x14233b), paint.Color(0x007a69)}
	for _, s := range eyes.Catalog {
		pal = append(pal, paint.Color(s.Tint))
	}
	for _, b := range sorted {
		if len(pal) == 256 {
			break
		}
		pal = append(pal, b.col)
	}
	return pal
}
func animate(t *ui.Type) {
	p := ui.Panel{Config: core.Defaults(), Poses: map[string]eyes.Pose{}}
	writeAnimation("docs/preview/blink.gif", 40, 5, func(step, frames int) *image.RGBA {
		for i, s := range eyes.Catalog {
			phase := math.Mod(1+float64(step)/float64(frames)-float64((i%4)+(i/4))*.054, 1)
			p.Poses[s.ID] = eyes.At(s.ID, phase, 1)
		}
		im, _ := ui.PanelImage(t, p, ui.Wide, 768)
		return im
	})
	writeAnimation("docs/preview/portraits.gif", 60, 5, func(step, frames int) *image.RGBA {
		c := paint.New(720, 592, 1)
		c.Clear(0x111723)
		for i, id := range []string{"aurora", "atlas"} {
			progress := math.Mod(float64(step)/float64(frames)+1-.075*float64(i), 1)
			pose := eyes.Timed(id, progress, 2, 100, 3)
			im := ui.BlinkImage(id, 632, pose, ui.Dark)
			draw.Draw(c.RGBA, im.Bounds().Add(image.Pt(44, 2+i*290)), im, image.Point{}, draw.Over)
		}
		return c.RGBA
	})
}
func writeAnimation(path string, frames, delay int, render func(int, int) *image.RGBA) {
	// The blink overlay starts completely transparent. Choose its palette
	// from an open frame so eyelids and highlights survive GIF quantization.
	reference, shift := 0, uint(4)
	if path == "docs/preview/delicate.gif" {
		reference, shift = frames/3, 3
	}
	pal := paletteFor(render(reference, frames), shift)
	g := gif.GIF{LoopCount: 0}
	idx := map[color.RGBA]uint8{}
	var last *image.Paletted
	for step := 0; step < frames; step++ {
		im := render(step, frames)
		out := image.NewPaletted(im.Bounds(), pal)
		diff := image.NewPaletted(im.Bounds(), pal)
		for i := range out.Pix {
			pix := im.Pix[i*4:]
			c := color.RGBA{pix[0], pix[1], pix[2], 255}
			n, ok := idx[c]
			if !ok {
				n = uint8(1 + pal[1:].Index(c))
				idx[c] = n
			}
			out.Pix[i] = n
			if last == nil || last.Pix[i] != n {
				diff.Pix[i] = n
			}
		}
		g.Image = append(g.Image, diff)
		g.Disposal = append(g.Disposal, gif.DisposalNone)
		g.Delay = append(g.Delay, delay)
		last = out
	}
	if path != "docs/preview/breaks.gif" && path != "docs/preview/depth.gif" {
		g.Delay[0] = 80
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	if err = gif.EncodeAll(f, &g); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}

func contrasts() {
	c := paint.New(900, 540, 1)
	for i, id := range []string{"lagoon", "ink", "mocha"} {
		y := i * 180
		for j, b := range []ui.Backdrop{ui.Light, ui.Dark, ui.Busy} {
			x := j * 300
			bg := []int{0xf6f6f9, 0x191f2e, 0xe1e4f0}[j]
			c.Rect(float64(x), float64(y), 300, 180, 0, bg)
			if j == 2 {
				for k := 0; k < 16; k++ {
					c.Rect(float64(x+6), float64(y+k*11+2), float64(282-k%3*15), 5, 2, 0x56667a)
				}
			}
			im := ui.BlinkImage(id, 240, eyes.Pose{Open: 1}, b)
			draw.Draw(c.RGBA, im.Bounds().Add(image.Pt(x+30, y+30)), im, image.Point{}, draw.Over)
		}
	}
	write("docs/preview/contrast.png", c.RGBA)
}
