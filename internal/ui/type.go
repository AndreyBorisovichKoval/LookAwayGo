package ui

import (
	"image"
	"math"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"lookawaygo/internal/paint"
)

type faceKey struct {
	px       int
	bold     bool
	japanese bool
}
type Type struct {
	regular, bold *opentype.Font
	cache         map[faceKey]font.Face
	japanese      bool
}

func NewType() *Type {
	load := func(name string, fallback []byte) *opentype.Font {
		if root := os.Getenv("WINDIR"); root != "" {
			if data, err := os.ReadFile(filepath.Join(root, "Fonts", name)); err == nil {
				if f, err := opentype.Parse(data); err == nil {
					return f
				}
			}
		}
		f, err := opentype.Parse(fallback)
		if err != nil {
			panic(err)
		}
		return f
	}
	return &Type{regular: load("segoeui.ttf", goregular.TTF), bold: load("seguisb.ttf", gobold.TTF), cache: map[faceKey]font.Face{}}
}
func (t *Type) face(px int, bold bool) font.Face {
	key := faceKey{max(8, px), bold, t.japanese}
	if f := t.cache[key]; f != nil {
		return f
	}
	if len(t.cache) > 96 {
		for k, f := range t.cache {
			f.Close()
			delete(t.cache, k)
		}
	}
	f := t.regular
	if bold {
		f = t.bold
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{DPI: 72, Size: float64(key.px), Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	mixed := &mixedFace{Face: face, key: key}
	t.cache[key] = mixed
	return mixed
}

// Windows UI fonts do not include Han characters. Defer opening the
// regional font collections until the first CJK character is rendered.
func collection(names ...string) func() *opentype.Font {
	return sync.OnceValue(func() *opentype.Font {
		root := os.Getenv("WINDIR")
		if root == "" {
			return nil
		}
		for _, name := range names {
			data, err := os.ReadFile(filepath.Join(root, "Fonts", name))
			if err != nil {
				continue
			}
			c, err := opentype.ParseCollection(data)
			if err != nil {
				continue
			}
			if f, err := c.Font(0); err == nil {
				return f
			}
		}
		return nil
	})
}

var symbols = collection("seguisym.ttf")
var han = collection("msyh.ttc", "simsun.ttc", "msjh.ttc", "msgothic.ttc")
var kana = collection("YuGothM.ttc", "meiryo.ttc", "msgothic.ttc", "msyh.ttc")

type mixedFace struct {
	font.Face
	key              faceKey
	symbol, regional font.Face
	tried            bool
}

func (f *mixedFace) selectFace(r rune) font.Face {
	if r == '★' {
		if f.symbol == nil {
			if src := symbols(); src != nil {
				f.symbol, _ = opentype.NewFace(src, &opentype.FaceOptions{DPI: 72, Size: float64(f.key.px), Hinting: font.HintingFull})
			}
		}
		if f.symbol != nil {
			return f.symbol
		}
	}
	if r < 0x2e80 {
		return f.Face
	}
	if !f.tried {
		f.tried = true
		get := han
		if f.key.japanese {
			get = kana
		}
		if src := get(); src != nil {
			f.regional, _ = opentype.NewFace(src, &opentype.FaceOptions{DPI: 72, Size: float64(f.key.px), Hinting: font.HintingFull})
		}
	}
	if f.regional != nil {
		return f.regional
	}
	return f.Face
}
func (f *mixedFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	return f.selectFace(r).Glyph(dot, r)
}
func (f *mixedFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	return f.selectFace(r).GlyphBounds(r)
}
func (f *mixedFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	return f.selectFace(r).GlyphAdvance(r)
}
func (f *mixedFace) Kern(a, b rune) fixed.Int26_6 {
	if a == '★' || b == '★' || a >= 0x2e80 || b >= 0x2e80 {
		return 0
	}
	return f.Face.Kern(a, b)
}
func (f *mixedFace) Close() error {
	if f.symbol != nil {
		f.symbol.Close()
	}
	if f.regional != nil {
		f.regional.Close()
	}
	return f.Face.Close()
}

type surface struct {
	paint.Canvas
	t *Type
}

func (s surface) fitText(str string, size, width float64) float64 {
	for size > 11 {
		face := s.t.face(int(math.Round(size*s.Scale)), true)
		if font.MeasureString(face, str).Ceil() <= s.X(width) {
			break
		}
		size--
	}
	return size
}

func (s surface) text(str string, x, y, size float64, bold bool, color int, align int) {
	f := s.t.face(int(math.Round(size*s.Scale)), bold)
	d := font.Drawer{Dst: s.RGBA, Src: image.NewUniform(paint.Color(color)), Face: f}
	px := s.X(x)
	if align != 0 {
		px -= d.MeasureString(str).Round() * align / 2
	}
	d.Dot = fixed.P(px, s.Y(y+size*.34))
	d.DrawString(str)
}
