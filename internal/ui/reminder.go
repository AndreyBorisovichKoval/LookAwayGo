package ui

import (
	"fmt"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"image"
	"image/draw"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
	"strings"
)

func plate(w int, dark bool) *image.RGBA {
	c := paint.New(w, w/2, float64(w)/240)
	c.Rect(0, 0, 240, 120, 50, 0xb4ced4)
	c.Rect(2, 2, 236, 116, 48, 0x101d32)
	fill := 0xdcecec
	if dark {
		fill = 0x20374d
	}
	c.Rect(4, 4, 232, 112, 46, fill)
	return c.RGBA
}

// Real skin is opaque around the eyes. A soft halo follows its alpha gradient.
func PhotoFrame(id string, p eyes.Pose, b Backdrop) *image.RGBA {
	src := eyes.PortraitFrame(id, p)
	out := image.NewRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	for i := 3; i < len(out.Pix); i += 4 {
		alpha := int(out.Pix[i])
		if alpha == 0 || alpha == 255 {
			continue
		}
		edge := alpha * (255 - alpha) / 255
		if b == Busy {
			edge = min(255-alpha, edge*2)
		}
		if b == Dark || b == Busy {
			light := edge
			if b == Busy {
				light = edge * alpha / 255
			}
			out.Pix[i-1] += byte(light)
			out.Pix[i-2] += byte(light)
			out.Pix[i-3] += byte(light)
		}
		out.Pix[i] += byte(edge)
	}
	return out
}

// BlinkImage renders a self-contained sample of the default style.
func BlinkImage(id string, width int, p eyes.Pose, b Backdrop) *image.RGBA {
	src := new(Renderer).Eyes(id, width, p, b, eyes.Sculpted, eyes.Adaptive, b == Dark)
	if src.Rect.Dx() == width {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, width, width/2))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst
}

type Notice struct {
	Kind                                                            core.Kind
	Mode                                                            int
	Motion                                                          float64
	Title, Text                                                     string
	Level, Seconds, Total                                           int
	Demo, Daily, Warning, Confirm, Paused, Watching, Dark, Contrast bool
}

func Card(t *Type, k core.Kind, secs, total, snooze, width int, dark bool) (*image.RGBA, image.Rectangle) {
	s := core.Defaults()
	s.Snooze = snooze
	im, hits := NoticeImage(t, Notice{Kind: k, Mode: s.BreakView(k), Title: s.Label(k), Text: s.Prompts(k)[0], Level: s.At(k).Level, Seconds: secs, Total: total, Dark: dark}, s, width)
	return im, hits[0].Rect
}
func NoticeImage(t *Type, n Notice, s core.Settings, width int) (*image.RGBA, []Hit) {
	return new(CardRenderer).Frame(t, n, s, width)
}

// Repaint just the illustration between countdown changes. The cache belongs
// to one overlay and its hit targets always match the last full layout.
type CardRenderer struct {
	last                    Notice
	im                      *image.RGBA
	hits                    []Hit
	language, theme, snooze int
}

func (r *CardRenderer) Frame(t *Type, n Notice, s core.Settings, width int) (*image.RGBA, []Hit) {
	t.japanese = s.Locale == "ja"
	key := n
	key.Motion = 0
	scale := float64(width) / 500
	height := float64(n.Height())

	p := Theme(n.Dark)
	if n.Contrast || s.Theme == 3 {
		p = Palette{0, 0, 0xffffff, 0xffffff, 0x777777, 0xffe733, 0x333333, 0}
	}
	tr := s.Tr

	label := tr("ПЕРЕРЫВ", "BREAK")
	if n.Demo {
		label = tr("ПРОБА", "TEST")
	}
	if n.Warning {
		label = tr("СКОРО ПЕРЕРЫВ", "UPCOMING BREAK")
	}
	if n.Confirm {
		label = tr("ГОТОВЫ?", "READY?")
	}
	if n.Paused {
		label = tr("ПАУЗА", "PAUSED")
	}
	if n.Watching {
		label = tr("ОТСЧЁТ ПРИОСТАНОВЛЕН", "COUNTDOWN PAUSED")
		n.Text = tr("Продолжим, когда вы отойдёте от компьютера.", "The timer will resume when you step away.")
	}
	if n.Daily {
		label = tr("ДНЕВНОЙ ЛИМИТ", "DAILY LIMIT")
	}
	if n.Illustrated() && r.im != nil && r.im.Rect.Dx() == width && key == r.last && r.language == s.Language() && r.theme == s.Theme && r.snooze == s.Snooze {
		c := surface{paint.CanvasFor(r.im, scale), t}
		bounds := image.Rect(int(12*scale), int(12*scale), int(488*scale)+1, int(203*scale)+1)
		draw.Draw(r.im, bounds, image.NewUniform(paint.Color(p.Paper)), image.Point{}, draw.Src)
		n.art(c, p, s, label)
		return r.im, r.hits
	}
	c := surface{paint.New(width, int(height*scale), scale), t}
	c.Rect(0, 0, 500, height, 27, p.Muted)
	c.Rect(2, 2, 496, height-4, 25, p.Paper)
	clock := fmt.Sprintf("%02d:%02d", n.Seconds/60, n.Seconds%60)
	barY := 206.
	if n.Illustrated() {
		barY = n.scene(c, p, s, label, clock)
	} else {
		c.text(label, 250, 27, 13, true, p.Accent, 1)
		c.text(n.Title, 250, 59, c.fitText(n.Title, 27, 462), true, p.Ink, 1)
		lines := wrap(c.t, n.Text, c.Scale, 450, 16)
		for i, line := range lines {
			c.text(line, 250, 100+float64(i)*20-float64(len(lines)-1)*10, 16, false, p.Muted, 1)
		}

		c.text(clock, 250, 160, 54, true, p.Accent, 1)
	}
	c.Rect(28, barY, 444, 6, 3, p.Border)
	if n.Total > 0 && n.Total > n.Seconds {
		c.Rect(28, barY, 444*float64(n.Total-n.Seconds)/float64(n.Total), 6, 3, p.Accent)
	}
	var hits []Hit
	defer func() {
		r.last, r.im, r.hits = key, c.RGBA, hits
		r.language, r.theme, r.snooze = s.Language(), s.Theme, s.Snooze
	}()
	button := func(x, w float64, title, action string, primary bool) {
		bg, fg := p.Soft, p.Accent
		if primary {
			bg, fg = p.Accent, p.On
		}
		y := height - 78
		c.Rect(x, y, w, 52, 13, bg)
		c.text(title, x+w/2, y+25, c.fitText(title, 15, w-10), true, fg, 1)
		hits = append(hits, Hit{image.Rect(c.X(x), c.Y(y), c.X(x+w), c.Y(y+52)), action})
	}
	later := fmt.Sprintf(tr("Отложить • %d мин", "Snooze • %d min"), s.Snooze)
	if n.Demo {
		button(129, 242, tr("Закрыть пробу", "Close test"), "close", true)
		return c.RGBA, hits
	}
	button(21, 179, later, "later", true)
	button(206, 44, "···", "more", false)
	switch {
	case n.Daily:
		button(258, 221, tr("Понятно", "Dismiss"), "done", false)
	case n.Warning, n.Confirm:
		name := tr("Начать сейчас", "Start now")
		if n.Confirm {
			name = tr("Я пошёл", "I'm going")
		}
		button(258, 221, name, "begin", false)
	default:
		pause := tr("Пауза", "Pause")
		if n.Paused {
			pause = tr("Дальше", "Resume")
		}
		if n.Level < 2 {
			button(256, 94, pause, "wait", false)
			button(356, 123, tr("Пропустить", "Skip"), "skip", false)
		} else {
			button(258, 221, pause, "wait", false)
		}
	}
	return c.RGBA, hits
}
func wrap(t *Type, str string, scale, limit, size float64) []string {
	f := t.face(int(size*scale), false)
	d := font.Drawer{Face: f}
	lines := []string{""}
	for _, word := range strings.Fields(str) {
		i := len(lines) - 1
		// A Chinese or Japanese sentence may have no spaces. Preserve its
		// remaining runes on the second line instead of dropping the tail.
		if float64(d.MeasureString(word).Round()) > limit*scale {
			for _, ch := range word {
				if float64(d.MeasureString(lines[i]+string(ch)).Round()) > limit*scale {
					if i == 1 {
						lines[1] = trim(lines[1]+"…", len([]rune(lines[1])))
						return lines
					}
					lines = append(lines, "")
					i++
				}
				lines[i] += string(ch)
			}
			continue
		}
		s := strings.TrimSpace(lines[i] + " " + word)
		if float64(d.MeasureString(s).Round()) > limit*scale {
			if i == 1 {
				lines[i] = trim(lines[i]+" …", len([]rune(lines[i])))
				break
			}
			lines = append(lines, word)
		} else {
			lines[i] = s
		}
	}
	return lines
}
func Badge(t *Type, s core.Settings, text string, w, h int, dark, demo bool) (*image.RGBA, []Hit) {
	t.japanese = s.Locale == "ja"
	c := surface{paint.New(w, h, float64(w)/290), t}
	p := Theme(dark)
	if !dark {
		p.Paper = 0xe2f0ef
	}
	height := float64(h) / c.Scale
	c.Rect(0, 0, 290, height, 14, p.Border)
	c.Rect(1, 1, 288, height-2, 13, p.Paper)
	if s.Caption {
		c.text(trim(text, 28), 145, 19, c.fitText(trim(text, 28), 14, 275), true, p.Ink, 1)
	}
	y := height - 22
	if demo {
		c.text(s.Tr("Закрыть пробу", "Close preview"), 145, y, 14, true, p.Accent, 1)
		return c.RGBA, []Hit{{c.Bounds(), "close"}}
	}
	c.text(fmt.Sprintf(s.Tr("Отложить • %d мин", "Snooze • %d min"), s.Snooze), 123, y, 14, true, p.Accent, 1)
	c.text("···", 255, y, 20, true, p.Accent, 1)
	return c.RGBA, []Hit{{image.Rect(0, c.Y(y-21), c.X(224), h), "later"}, {image.Rect(c.X(224), c.Y(y-21), w, h), "more"}}
}
