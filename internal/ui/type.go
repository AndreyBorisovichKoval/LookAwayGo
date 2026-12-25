package ui

import (
	"image"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"lookawaygo/internal/paint"
)

type faceKey struct {
	px   int
	bold bool
}
type Type struct {
	regular, bold *opentype.Font
	cache         map[faceKey]font.Face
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
	return &Type{load("segoeui.ttf", goregular.TTF), load("seguisb.ttf", gobold.TTF), map[faceKey]font.Face{}}
}
func (t *Type) face(px int, bold bool) font.Face {
	key := faceKey{max(8, px), bold}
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
	t.cache[key] = face
	return face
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
