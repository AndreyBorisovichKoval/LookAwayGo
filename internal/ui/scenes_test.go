package ui

import (
	"bytes"
	"golang.org/x/image/math/fixed"
	"image"
	"lookawaygo/internal/core"
	"lookawaygo/internal/eyes"
	"reflect"
	"testing"
)

func TestSceneLayouts(t *testing.T) {
	fonts := NewType()
	s := core.Defaults()
	for _, k := range []core.Kind{core.Far, core.Walk} {
		for _, view := range []int{core.SceneWithText, core.SceneOnly, core.TextOnly} {
			n := Notice{Kind: k, Mode: view, Seconds: 15, Total: 20, Title: s.Label(k), Text: s.Prompts(k)[0]}
			im, hits := NoticeImage(fonts, n, s, 500)
			n.Motion = .3
			moving, buttons := NoticeImage(fonts, n, s, 500)
			if !reflect.DeepEqual(hits, buttons) || bytes.Equal(im.Pix, moving.Pix) != (view == core.TextOnly) {
				t.Fatal(k, view, "motion or controls")
			}
			n.Title, n.Text = "different", "caption"
			changed, _ := NoticeImage(fonts, n, s, 500)
			if bytes.Equal(moving.Pix, changed.Pix) != (view == core.SceneOnly) {
				t.Fatal(k, view, "text visibility")
			}
			s.Reduced = true
			n.Title, n.Text = s.Label(k), s.Prompts(k)[0]
			still, _ := NoticeImage(fonts, n, s, 500)
			if !bytes.Equal(im.Pix, still.Pix) {
				t.Fatal("static mode")
			}
			s.Reduced = false
			for _, screen := range []Screen{{Work: image.Rect(-2560, 0, 0, 1380), DPI: 120}, {Work: image.Rect(0, 0, 640, 460), DPI: 192}} {
				r := screen.NoticeArea(n.Height())
				if !r.In(screen.Work) {
					t.Fatal(r)
				}
				n.Level = 3
				n.Dark, n.Contrast = true, true
				im, buttons = NoticeImage(fonts, n, s, r.Dx())
				if im.Rect.Size() != r.Size() || buttons[0].Action != "later" || buttons[1].Action != "more" {
					t.Fatal(r, buttons)
				}
				for _, b := range buttons {
					if b.Action == "skip" || !b.Rect.In(im.Bounds()) {
						t.Fatal(b)
					}
				}
			}
			n.Warning = true
			if n.Illustrated() || n.Height() != 316 {
				t.Fatal("warning")
			}
			n.Warning, n.Daily = false, true
			if n.Illustrated() {
				t.Fatal("daily limit")
			}
		}
	}
}
func TestTajikLabelsAndGlyphs(t *testing.T) {
	s := core.Defaults()
	s.Tajik = true
	if len(DayNames(s)) != 7 {
		t.Fatal("weekdays")
	}
	for _, eye := range eyes.Catalog {
		name := EyeName(s, eye)
		if name == "" || name[0] < '\x80' {
			t.Errorf("missing name: %s", name)
		}
	}
	fonts := NewType()
	for _, bold := range []bool{true, false} {
		f := fonts.face(18, bold)
		for _, r := range "ҒғӢӣҚқӮӯҲҳҶҷ" {
			if _, _, _, _, ok := f.Glyph(fixed.P(0, 20), r); !ok {
				t.Errorf("missing glyph %c, bold=%t", r, bold)
			}
		}
	}
	for _, narrow := range []bool{false, true} {
		w, h := Dimensions(narrow)
		p := Panel{Config: s, Page: "settings", Portrait: narrow, Section: SceneSection}
		im, hits := PanelImage(fonts, p, w, h)
		for _, item := range hits {
			if !item.Rect.In(im.Bounds()) || HitTest(hits, item.Rect.Min.Add(item.Rect.Max).Div(2)) != item.Action {
				t.Fatal(item)
			}
		}
	}
}
