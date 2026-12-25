package ui

import (
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
)

const GraphicsSection = 10

func (v *panelView) graphicsSettings(x, w float64) {
	s := v.Config
	tr := s.Tr
	fields := v.Panel.Fields(&s)
	v.Rect(x, 188, w, 191, 18, v.Paper)
	cw := (w - 36) / 3
	for i, style := range []int{eyes.Sculpted, eyes.Classic, eyes.Minimal} {
		left := x + 10 + float64(i)*(cw+8)
		active := style == s.Graphics
		col, fg := v.BG, v.Ink
		key := []string{"visual:0", "visual:1", "visual:2"}[i]
		if active {
			col, fg = v.Soft, v.Accent
			v.Rect(left, 198, cw, 171, 14, v.Accent)
		} else if v.Hover == key {
			col = v.Soft
		}
		v.Rect(left+2, 200, cw-4, 167, 12, col)
		eyes.DrawStyle(v.Canvas, "lagoon", left+cw/2, 263, cw-14, eyes.Pose{Open: 1}, style, s.Quality, v.Dark)
		v.text(fields[0].Choices[style], left+cw/2, 330, v.fitText(fields[0].Choices[style], 14, cw-12), true, fg, 1)
		if active {
			v.Rect(left+cw/2-12, 350, 24, 4, 2, v.Accent)
		}
		v.hit(left, 198, cw, 171, key)
	}
	v.Rect(x, 391, w, 125, 16, v.Paper)
	v.text(fields[1].Title, x+15, 414, 16, true, v.Ink, 0)
	v.text([]string{tr("Под размер экрана, частота кадров меняется автоматически", "Native size, adaptive frame rate"), tr("До 1280 пикселей, меньше кадров", "Up to 1280 px, fewer frames"), tr("Под размер экрана, до 60 кадров/с", "Native size, up to 60 fps"), tr("Больше деталей и усиленное сглаживание", "Extra detail and smoothing")}[s.Quality], x+15, 439, 13, false, v.Muted, 0)
	for i, label := range fields[1].Choices {
		key := []string{"quality:0", "quality:1", "quality:2", "quality:3"}[i]
		cw := (w - 24) / 4
		xx := x + 12 + float64(i)*cw
		col, fg := v.BG, v.Ink
		if i == s.Quality {
			col, fg = v.Accent, v.On
		} else if v.Hover == key {
			col = v.Soft
		}
		v.Rect(xx+2, 457, cw-4, 44, 10, col)
		v.text(label, xx+cw/2, 478, v.fitText(label, 13, cw-12), true, fg, 1)
		v.hit(xx+2, 457, cw-4, 44, key)
	}
	v.Rect(x, 528, w, 141, 16, v.Paper)
	for i, k := range []string{"preview", "demo:1", "demo:2"} {
		left := x + 12 + float64(i)*(w-24)/3
		cw := (w - 24) / 3
		label := s.Label([...]core.Kind{core.Blink, core.Far, core.Walk}[i])
		v.text(label, left+cw/2, 563, v.fitText(label, 15, cw-12), true, v.Ink, 1)
		v.button(left+4, 591, cw-8, 52, tr("Проверить", "Test"), k, true)
	}
}

// Renderer lives as long as one overlay. Never keep a display-sized cache
// in the tray between notifications.
type Renderer struct {
	id                    string
	width, style, quality int
	bg                    Backdrop
	dark                  bool
	pair                  *eyes.Pair
	skin, photo           *image.RGBA
	photoPose             eyes.Pose
}

// Eyes returns a borrowed frame. Read it before the next call and
// copy it before applying any in-place postprocessing.
func (r *Renderer) Eyes(id string, w int, p eyes.Pose, b Backdrop, style, quality int, dark bool) *image.RGBA {
	if eyes.Human(id) {
		if r.skin == nil || r.id != id || r.bg != b {
			base := PhotoFrame(id, eyes.Pose{Open: 1}, b)
			*r = Renderer{id: id, bg: b, skin: base, photo: image.NewRGBA(base.Bounds())}
		} else if p.SamePortrait(r.photoPose) {
			return r.photo
		}
		r.photoPose = p
		eyes.DrawPortrait(r.photo, r.skin, id, p)
		return r.photo
	}
	if id == "" {
		return plate(w, dark)
	}

	if r.pair == nil || r.id != id || r.width != w || r.style != style || r.quality != quality || r.bg != b || r.dark != dark {
		var base *image.RGBA
		if b == Busy || style == eyes.Classic && b == Dark && (id == "ink" || id == "pixel") {
			c := paint.New(w, w/2, float64(w)/240)
			c.Rect(0, 0, 240, 120, 50, 0xb4ced4)
			c.Rect(1.5, 1.5, 237, 117, 49, 0x152945)
			if dark && (style != eyes.Classic || id != "ink" && id != "pixel") {
				c.Gradient(paint.Box(3, 3, 234, 114, 48), 0x243f59, 0x101b36)
			} else {
				c.Gradient(paint.Box(3, 3, 234, 114, 48), 0xdcecec, 0xb7d6da)
			}
			base = c.RGBA
		}
		*r = Renderer{id: id, width: w, style: style, quality: quality, bg: b, dark: dark, pair: eyes.NewPair(id, w, style, quality, b == Dark || b == Busy && dark, base)}
	}
	return r.pair.Frame(p)
}
