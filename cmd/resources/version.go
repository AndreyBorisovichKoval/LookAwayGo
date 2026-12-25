package main

import (
	"encoding/binary"
	"fmt"
	"unicode/utf16"

	"lookawaygo/internal/core"
)

// Each VERSIONINFO node is DWORD-aligned. Text lengths count UTF-16 words,
// including their terminator. Binary lengths count bytes.
func versionNode(key string, text bool, value []byte, children ...[]byte) []byte {
	var node buffer
	size := len(value)
	kind := uint16(0)
	if text {
		size /= 2
		kind = 1
	}
	node.write([3]uint16{0, uint16(size), kind})
	node.write(utf16.Encode([]rune(key + "\x00")))
	node.align()
	node.Write(value)
	for _, data := range children {
		node.align()
		node.Write(data)
	}
	binary.LittleEndian.PutUint16(node.Bytes(), uint16(node.Len()))
	return node.Bytes()
}
func versionData() []byte {
	var a, b, c uint32
	if n, err := fmt.Sscanf(core.Version, "%d.%d.%d", &a, &b, &c); n != 3 || err != nil || fmt.Sprintf("%d.%d.%d", a, b, c) != core.Version {
		panic("expected a stable version")
	}
	ms, ls := a<<16|b, c<<16
	var fixed, lang buffer
	fixed.write([13]uint32{0xFEEF04BD, 0x10000, ms, ls, ms, ls, 0x3F, 0, 0x40004, 1, 0, 0, 0})
	lang.write([2]uint16{0x0409, 1200})
	var entries [][]byte
	for _, pair := range [][2]string{
		{"CompanyName", "KovaLAB • Tech"}, {"FileDescription", "LookAwayGo"}, {"ProductName", "LookAwayGo"},
		{"OriginalFilename", "LookAwayGo.exe"}, {"FileVersion", core.Version}, {"ProductVersion", core.Version},
		{"Comments", "Release " + core.ReleaseDate}, {"LegalCopyright", "© 2026 KovaLAB • Tech"},
	} {
		var str buffer
		str.write(utf16.Encode([]rune(pair[1] + "\x00")))
		entries = append(entries, versionNode(pair[0], true, str.Bytes()))
	}
	table := versionNode("040904B0", true, nil, entries...)
	return versionNode("VS_VERSION_INFO", false, fixed.Bytes(), versionNode("StringFileInfo", true, nil, table), versionNode("VarFileInfo", true, nil, versionNode("Translation", false, lang.Bytes())))
}
