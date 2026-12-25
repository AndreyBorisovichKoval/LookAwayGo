package media

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestMedia(t *testing.T) {
	dir := t.TempDir()
	save := func(name string, v []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, v, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	data := Tone(0, 75, false)
	b, err := Wave(save("test.wav", data), 0)
	if err != nil || !bytes.Equal(b[44:], make([]byte, len(b)-44)) {
		t.Fatal(err)
	}
	if _, err = Wave(save("bad.wav", data[:100]), 50); err == nil {
		t.Fatal("invalid wave accepted")
	}
	im := image.NewPaletted(image.Rect(0, 0, 12, 12), color.Palette{color.White, color.Black})
	var out bytes.Buffer
	if err = gif.EncodeAll(&out, &gif.GIF{Image: []*image.Paletted{im, im}, Delay: []int{3, 11}}); err != nil {
		t.Fatal(err)
	}
	a, err := Load(save("test.gif", out.Bytes()))
	if err != nil || len(a.frames) != 2 {
		t.Fatal(err)
	}
	a.Draw(image.NewRGBA(image.Rect(0, 0, 300, 150)), 40)
	out.Reset()
	if err := png.Encode(&out, im); err != nil {
		t.Fatal(err)
	}
	save("1.png", out.Bytes())
	save("2.png", out.Bytes())
	if a, err = Load(dir); err != nil || len(a.frames) != 2 {
		t.Fatal(err)
	}
	if _, err = Load(save("bad.webp", []byte("broken"))); err == nil {
		t.Fatal("broken image accepted")
	}
}
