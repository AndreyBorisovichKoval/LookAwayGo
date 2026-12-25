package paint

import "encoding/binary"

// Four lanes, in low-to-high R, B, G, A order. Eight bits between
// adjacent samples let one integer multiply blend all four channels.
func Wide(p []byte) uint64 {
	v := uint64(binary.LittleEndian.Uint32(p))
	return (v | v<<24) & 0x00ff00ff00ff00ff
}
func Lerp(a, b, w uint64) uint64 {
	return ((a*(256-w) + b*w + 0x0080008000800080) >> 8) & 0x00ff00ff00ff00ff
}

// Bilinear samples a 2x2 block at a subpixel offset. The caller supplies
// a valid block origin and fixed point weights between 0 and 256.
func Bilinear(p []byte, stride int, wx, wy uint64) uint64 {
	a, b := p[:8], p[stride:stride+8]
	u := Lerp(Wide(a), Wide(a[4:]), wx)
	v := Lerp(Wide(b), Wide(b[4:]), wx)
	return Lerp(u, v, wy)
}
