package ui

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strconv"

	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"lookawaygo/internal/paint"
)

const VisibilitySection = 11

func EyeModes(s core.Settings) []string {
	return []string{s.Tr("Деликатный", "Delicate"), s.Tr("Стандартный", "Standard"), s.Tr("Заметный", "Prominent")}
}
func nightRange(s core.Settings) string {
	if s.NightFrom == s.NightTo {
		return s.Tr("Круглосуточно", "All day")
	}
	return TimeOfDay(s.NightFrom) + " – " + TimeOfDay(s.NightTo)
}

func (v *panelView) visibilitySettings(x, w float64) {
	s := v.Config
	tr := s.Tr
	night := s.NightAt(v.Now)
	cw := (w - 20) / 3
	for i, label := range EyeModes(s) {
		left := x + float64(i)*(cw+10)
		key := "eyemode:" + strconv.Itoa(i)
		bg, fg := v.Paper, v.Ink
		if i == s.EyeMode {
			bg, fg = v.Soft, v.Accent
			v.Rect(left, 188, cw, 155, 16, v.Accent)
		} else if v.Hover == key {
			bg = v.Soft
		}
		v.Rect(left+2, 190, cw-4, 151, 14, bg)
		v.Gradient(paint.Box(left+9, 197, cw-18, 94, 11), 0x253e57, 0x101c32)
		sample := s
		sample.EyeMode = i
		width := max(2, v.X(min(184., cw-16))&^1)
		im := new(Renderer).Eyes("lagoon", width, eyes.Pose{Open: 1}, Dark, s.Graphics, s.Quality, true)
		EyeTone(sample, night).Apply(im)
		pt := image.Pt(v.X(left+cw/2)-width/2, v.Y(244)-width/4)
		alpha := byte((EyeOpacity(sample, Dark)*255 + 50) / 100)
		draw.DrawMask(v.RGBA, im.Bounds().Add(pt), im, image.Point{}, image.NewUniform(color.Alpha{A: alpha}), image.Point{}, draw.Over)
		v.text(label, left+cw/2, 314, v.fitText(label, 15, cw-14), true, fg, 1)
		if i == s.EyeMode {
			v.Rect(left+cw/2-13, 331, 26, 4, 2, v.Accent)
		}
		v.hit(left, 188, cw, 155, key)
	}

	v.Rect(x, 354, w, 165, 16, v.Paper)
	v.text(tr("Непрозрачность", "Opacity"), x+16, 381, 17, true, v.Ink, 0)
	method := tr("Авто по фону", "Match background")
	v.text(method, x+w-73, 381, v.fitText(method, 14, w-255), true, v.Muted, 2)
	v.switchAt(x+w-57, 370, s.AutoOpacity)
	v.hit(x, 354, w, 52, "opt:autoopacity")
	// Show effective opacity on three synthetic backdrops. No desktop pixels
	// are sampled just to display the settings panel.
	for i, b := range []Backdrop{Dark, Light, Busy} {
		width := (w - 44) / 3
		left := x + 14 + float64(i)*(width+8)
		label := []string{tr("Тёмный фон", "Dark background"), tr("Светлый фон", "Light background"), tr("Пёстрый фон", "Busy background")}[i]
		value := strconv.Itoa(EyeOpacity(s, b)) + "%"
		v.Rect(left, 406, width, 47, 10, v.BG)
		if w < 500 {
			v.text(label, left+width/2, 418, v.fitText(label, 13, width-12), true, v.Muted, 1)
			v.text(value, left+width/2, 439, 15, true, v.Accent, 1)
			continue
		}
		v.Rect(left+10, 421, 17, 17, 5, v.Border)
		switch b {
		case Dark:
			v.Rect(left+11, 422, 15, 15, 4, 0x1c3046)
		case Light:
			v.Rect(left+11, 422, 15, 15, 4, 0xf4f8fb)
		case Busy:
			for n, c := range []int{0x345778, 0xf5a64b, 0x44b9ac, 0x7570be} {
				v.Rect(left+11+8*float64(n%2), 422+8*float64(n/2), 7, 7, 2, c)
			}
		}
		v.text(label, left+35, 429, v.fitText(label, 13, width-89), true, v.Muted, 0)
		v.text(value, left+width-11, 429, 15, true, v.Accent, 2)

	}

	f, _ := v.Panel.Number(&s, "opacity")
	v.numberRow(f, x, 457, w, 60)

	v.Rect(x, 531, w, 69, 16, v.Paper)
	v.switchAt(x+16, 554, s.NightEyes)
	label := tr("Мягче ночью", "Softer at night")
	y := 565.
	if night {
		y -= 10
		v.text(tr("Ночной режим активен", "Night mode active"), x+71, 577, 12, false, v.Muted, 0)
	}
	v.text(label, x+71, y, v.fitText(label, 15, w-270), true, v.Ink, 0)
	v.hit(x, 531, w-193, 69, "opt:nighteyes")
	v.drop(x+w-184, 545, 169, 41, nightRange(s), "opt:nighthours", false)
	in, out := s.FadeTimes()
	hint := fmt.Sprintf(tr("Появление %d мс  ·  исчезновение %d мс", "Fade in %d ms  ·  out %d ms"), in.Milliseconds(), out.Milliseconds())
	if s.Reduced {
		hint = tr("Неподвижные глаза", "Static eyes")
	}
	v.text(hint, x+5, 641, v.fitText(hint, 14, w-185), true, v.Muted, 0)
	v.button(x+w-165, 615, 165, 52, tr("Показать глаза", "Preview eyes"), "preview", true)
}
