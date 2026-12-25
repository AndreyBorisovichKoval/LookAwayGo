package ui

import (
	"image"
	"lookawaygo/internal/paint"
	"strconv"
)

// DisplayID is independent of reminder state, styling and the shuffle queue.
func DisplayID(t *Type, number, size int) *image.RGBA {
	c := surface{paint.New(size, size, float64(size)/144), t}
	c.Rect(1, 1, 142, 142, 29, 0xffffff)
	c.Rect(4, 4, 136, 136, 26, 0x10263b)
	c.Rect(16, 16, 112, 112, 17, 0x05776c)
	text := strconv.Itoa(number)
	c.text(text, 72, 71, c.fitText(text, 84, 102), true, 0xffffff, 1)
	return c.RGBA
}
