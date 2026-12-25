// Package media reads only explicitly selected local files and produces
// short PCM notifications in memory. No system volume changes.
package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

var le = binary.LittleEndian
var ErrLocal = errors.New("select a local file")
var ErrLarge = errors.New("file too large")
var ErrWave = errors.New("WAV PCM 16-bit, mono/stereo, ≤ 10 s")

func local(path string) bool {
	return filepath.IsAbs(path) && !strings.HasPrefix(filepath.ToSlash(path), "//")
}
func read(path string, limit int64) ([]byte, error) {
	if !local(path) {
		return nil, ErrLocal
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, ErrLarge
	}
	return data, err
}
func Tone(n, volume int, end bool) []byte {
	const rate = 22050
	freq := [3]float64{587.33, 783.99, 523.25}[n%3]
	const count = rate * 55 / 100
	data := make([]byte, 44+count*2)
	copy(data, "RIFF")
	le.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	le.PutUint32(data[16:], 16)
	le.PutUint16(data[20:], 1)
	le.PutUint16(data[22:], 1)
	le.PutUint32(data[24:], rate)
	le.PutUint32(data[28:], rate*2)
	le.PutUint16(data[32:], 2)
	le.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	le.PutUint32(data[40:], count*2)
	for i := range count {
		t := float64(i) / rate
		note := func(f, x float64) float64 {
			if x < 0 {
				return 0
			}
			phase := 2 * math.Pi * x * f
			return (math.Sin(phase) + .12*math.Sin(2*phase)) * math.Min(1, 90*x) * math.Exp(-10*x)
		}
		a, b := freq, freq*1.5
		if end {
			a, b = b, a
		}
		sample := (note(a, t) + .72*note(b, t-.135)) * math.Min(1, (.55-t)*55)
		le.PutUint16(data[44+i*2:], uint16(int16(177*float64(volume)*sample)))
	}
	return data
}
func Wave(path string, volume int) ([]byte, error) {
	data, err := read(path, 4<<20)
	if err != nil {
		return nil, err
	}
	bad := ErrWave
	if len(data) < 44 || !bytes.Equal(data[:4], []byte("RIFF")) || string(data[8:12]) != "WAVE" || int(le.Uint32(data[4:]))+8 != len(data) {
		return nil, bad
	}
	rate := 0
	for at := 12; at+8 <= len(data); {
		n := int(le.Uint32(data[at+4:]))
		if at+8+n > len(data) {
			return nil, bad
		}
		v := data[at+8 : at+8+n]
		switch string(data[at : at+4]) {
		case "fmt ":
			if n < 16 || le.Uint16(v) != 1 || le.Uint16(v[14:]) != 16 {
				return nil, bad
			}
			channels, hz := int(le.Uint16(v[2:])), int(le.Uint32(v[4:]))
			if channels < 1 || channels > 2 || hz < 8000 || hz > 192000 {
				return nil, bad
			}
			rate = hz * channels * 2
		case "data":
			if rate == 0 || n == 0 || n > rate*10 || n%2 != 0 {
				return nil, bad
			}
			for i := 0; i < n; i += 2 {
				le.PutUint16(v[i:], uint16(int(int16(le.Uint16(v[i:])))*volume/100))
			}
			return data, nil
		}
		at += 8 + n + n%2
	}
	return nil, bad
}
