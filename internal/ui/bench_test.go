package ui

import (
	"lookawaygo/internal/eyes"
	"testing"
)

func BenchmarkBlink(b *testing.B) {
	for _, id := range []string{"lagoon", "cosmos", "atlas"} {
		for _, bg := range []Backdrop{Busy, Light} {
			b.Run(id+[]string{"plain", "dark", "busy"}[bg], func(b *testing.B) {
				_ = BlinkImage(id, 768, eyes.Pose{Open: 1}, bg)
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = BlinkImage(id, 768, eyes.Pose{Open: .49, LookX: 1}, bg)
				}
			})
		}
	}
}
