package ui

import (
	"image"
	"lookawaygo/internal/core"
)

func PrimaryIndex(screens []Screen) int {
	for i, s := range screens {
		if image.Pt(0, 0).In(s.Bounds) {
			return i
		}
	}
	return 0
}

// Earlier profiles stored a one-based ordinal offset by the two dynamic choices.
func DisplayIndex(screens []Screen, s core.Settings) int {
	if s.Monitor < 3 {
		return -1
	}
	if s.DisplayNumber == 0 {
		if i := s.Monitor - 3; i < len(screens) {
			return i
		}
	} else {
		for i, sc := range screens {
			if sc.Number == s.DisplayNumber {
				return i
			}
		}
	}
	return -1
}
