package ui

import (
	"encoding/json"
	"golang.org/x/image/math/fixed"
	"image"
	"lookawaygo/internal/core"
	"os"
	"strings"
	"testing"
)

func TestDisplayTargets(t *testing.T) {
	a := Screen{Number: 5, Bounds: image.Rect(-1920, 0, 0, 1080), DPI: 96}
	b := Screen{Number: 3, Bounds: image.Rect(0, 0, 3840, 2160), DPI: 192}
	p := Panel{Page: "settings", Config: core.Defaults(), Displays: []Screen{a, b}}
	s := p.Config
	s.Monitor = 3
	s.DisplayNumber = 5
	for _, tc := range []struct {
		screens []Screen
		idx     int
	}{{[]Screen{a, b}, 0}, {[]Screen{b, a}, 1}, {[]Screen{b}, -1}} {
		p.Displays = tc.screens
		if DisplayIndex(tc.screens, s) != tc.idx || tc.screens[PrimaryIndex(tc.screens)].Number != 3 {
			t.Error("incorrect fallback or target")
		}
		for _, section := range []int{0, 1} {
			p.Section = section
			seen := false
			for _, f := range p.Fields(&s) {
				if f.Key == "monitor" {
					seen = true
					if len(f.Choices) != 3+len(tc.screens) || tc.idx >= 0 && !strings.Contains(f.Value, "1920×1080") || tc.idx < 0 && !strings.Contains(f.Value, "основной") {
						t.Error(f)
					}
				}
			}
			if !seen {
				t.Error("missing monitor row")
			}
		}
	}
}
func TestLegacyVisibility(t *testing.T) {
	var old core.Settings
	if err := json.Unmarshal([]byte(`{"version":2,"auto_opacity":true,"opacity":70}`), &old); err != nil {
		t.Fatal(err)
	}
	for i, b := range []Backdrop{Dark, Light, Busy} {
		if EyeOpacity(old, b) != []int{62, 70, 80}[i] {
			t.Fatal("changed existing automatic choice")
		}
	}
	old.AutoOpacity = false
	old.Alpha = 32
	if EyeOpacity(old, Busy) != 32 {
		t.Fatal("manual changed")
	}
}
func TestLocalizedUI(t *testing.T) {
	fonts := NewType()
	s := core.Defaults()
	for i, lang := range core.Languages {
		s.SetLanguage(i)
		if len(DayNames(s)) != 7 {
			t.Errorf("%s weekdays", lang)
		}
		if os.Getenv("WINDIR") != "" {
			fonts.japanese = s.Locale == "ja"
			chars := lang + " ★ " + s.Label(core.Far) + " " + s.Label(core.Blink) + " " + s.Label(core.Walk)
			if i >= 3 {
				data, err := os.ReadFile("../core/locales/" + s.Locale + ".json")
				if err != nil {
					t.Fatal(err)
				}
				var messages map[string]string
				if err := json.Unmarshal(data, &messages); err != nil {
					t.Fatal(err)
				}
				for _, val := range messages {
					chars += val
				}
			}
			for _, bold := range []bool{false, true} {
				f := fonts.face(18, bold)
				seen := map[rune]bool{}
				for _, ch := range chars {
					if ch == '\n' || seen[ch] {
						continue
					}
					seen[ch] = true
					if _, _, _, _, ok := f.Glyph(fixed.P(0, 18), ch); !ok {
						t.Errorf("%s %U %c missing, bold %v", lang, ch, ch, bold)
					}
				}
			}
		}
		for _, portrait := range []bool{false, true} {
			w, h := Dimensions(portrait)
			for _, section := range []int{0, 8, VisibilitySection} {
				p := Panel{Config: s, Page: "settings", Section: section, Portrait: portrait, Dark: portrait, MonitorCount: 2}
				im, hits := PanelImage(fonts, p, w, h)
				for _, hit := range hits {
					if !hit.Rect.In(im.Bounds()) || HitTest(hits, hit.Rect.Min.Add(hit.Rect.Max).Div(2)) != hit.Action {
						t.Fatal(lang, hit)
					}
				}
			}
		}
	}
}
