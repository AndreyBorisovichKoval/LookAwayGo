package ui

import (
	"fmt"
	"lookawaygo/internal/core"
	"lookawaygo/internal/paint"
	"lookawaygo/internal/scenes"
	"math"
)

const SceneSection = 9

func SceneModes(s core.Settings) []string {
	return []string{s.Tr("Анимация + текст", "Animation + text"), s.Tr("Только анимация", "Animation only"), s.Tr("Только текст", "Text only")}
}

func (v *panelView) sceneSettings(x, w float64) {
	s := v.Config
	tr := s.Tr
	col := (w - 14) / 2
	for i, k := range []core.Kind{core.Far, core.Walk} {
		left := x + float64(i)*(col+14)
		v.Rect(left, 188, col, 390, 17, v.Paper)
		art := (col - 20) * .4
		scenes.Draw(v.Canvas, left+10, 198+(116-art)/2, col-20, 0, k == core.Walk, v.Dark, s.Graphics, s.Quality)
		v.text(s.Label(k), left+col/2, 339, v.fitText(s.Label(k), 19, col-18), true, v.Ink, 1)
		for j, mode := range SceneModes(s) {
			active := s.BreakView(k) == j
			key := fmt.Sprintf("viewmode:%d", i*3+j)
			yy := 364 + float64(j)*48
			bg, fg := v.Paper, v.Ink
			if active {
				bg, fg = v.Soft, v.Accent
			} else if v.Hover == key {
				bg = paint.Mix(v.Paper, v.Accent, .08)
			}
			v.Rect(left+10, yy, col-20, 42, 11, bg)
			ink := v.Muted
			if active {
				ink = v.Accent
			}
			v.Dot(left+30, yy+21, 9, ink)
			v.Dot(left+30, yy+21, 7, bg)
			if active {
				v.Dot(left+30, yy+21, 4.8, ink)
			}
			v.text(mode, left+49, yy+20, v.fitText(mode, 15, col-65), active, fg, 0)
			v.hit(left+10, yy, col-20, 42, key)
		}
		v.button(left+14, 518, col-28, 45, tr("Проверить", "Test"), fmt.Sprintf("demo:%d", k), true)
	}
	v.Rect(x, 592, w, 77, 15, v.Paper)
	v.text(tr("Анимация весь перерыв", "Animate throughout break"), x+15, 615, 16, true, v.Ink, 0)
	hint := tr("Движение остановится через 8 секунд.", "Motion stops after 8 seconds.")
	if s.LoopScenes {
		hint = tr("Движение до конца перерыва.", "Motion continues until the break ends.")
	}
	if s.Reduced {
		hint = tr("«Меньше движения» включено. Сцены неподвижны.", "Reduced motion is on. Scenes stay still.")
	}
	v.text(hint, x+15, 645, v.fitText(hint, 13, w-92), false, v.Muted, 0)
	colToggle, dx := v.Border, 0.
	if s.LoopScenes {
		colToggle, dx = v.Accent, 18
	}
	v.Rect(x+w-63, 614, 43, 24, 12, colToggle)
	v.Dot(x+w-51+dx, 626, 9, v.Paper)
	v.hit(x, 592, w, 77, "opt:loop")
}

func (n Notice) Illustrated() bool {
	return !n.Daily && !n.Warning && (n.Kind == core.Far || n.Kind == core.Walk) && n.Mode != core.TextOnly
}
func (n Notice) Height() int {
	if !n.Illustrated() {
		return 316
	}
	if n.Mode == core.SceneOnly {
		return 376
	}
	return 426
}

// No instruction is painted in the illustration-only mode. Persistent status
// and actions stay outside the scene for legibility on any background.
func (n Notice) art(c surface, p Palette, s core.Settings, label string) {
	seconds := n.Motion
	if s.Reduced {
		seconds = 0
	}
	scenes.Draw(c.Canvas, 12, 12, 476, seconds, n.Kind == core.Walk, n.Dark, s.Graphics, s.Quality)
	if n.Paused || n.Watching || n.Demo || n.Confirm {
		width := math.Min(442, math.Max(94, 26+float64(len([]rune(label)))*9.1))
		c.Rect(23, 24, width, 30, 15, p.Paper)
		c.text(label, 23+width/2, 38, 12, true, p.Ink, 1)
	}
}
func (n Notice) scene(c surface, p Palette, s core.Settings, label, clock string) float64 {
	n.art(c, p, s, label)
	if n.Mode == core.SceneOnly {
		c.text(clock, 250, 240, 45, true, p.Accent, 1)
		return 281
	}
	c.text(n.Title, 26, 238, c.fitText(n.Title, 27, 306), true, p.Ink, 0)
	c.text(clock, 474, 236, 40, true, p.Accent, 2)
	lines := wrap(c.t, n.Text, c.Scale, 444, 17)
	for i, line := range lines {
		c.text(line, 27, 286+float64(i)*22-float64(len(lines)-1)*11, 17, false, p.Muted, 0)
	}
	return 331
}
