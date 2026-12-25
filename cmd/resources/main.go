// Command resources writes the Windows icon and its x64 COFF resource object.
// It uses the same icon as the tray and requires no C compiler.
package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"image/png"
	"lookawaygo/internal/core"
	"os"

	"lookawaygo/internal/paint"
	"lookawaygo/internal/ui"
)

type buffer struct{ bytes.Buffer }

func (b *buffer) write(v any) {
	if err := binary.Write(&b.Buffer, binary.LittleEndian, v); err != nil {
		panic(err)
	}
}
func (b *buffer) align() {
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
}

// Windows addresses icon resources by type, ID and language. Emit the
// tree first, followed by IMAGE_RESOURCE_DATA_ENTRY records and PNG data.
func iconObject(icons [][]byte, group []byte) buffer {
	var section, images, relocs buffer
	n := uint32(len(icons))
	const directory = uint32(1 << 31)
	const types = uint32(40)
	groups := types + 16 + n*8
	versions := groups + 24
	languages := versions + 24
	entries := languages + 24*(n+2)
	payload := entries + 16*(n+2)
	header := func(count uint32) { section.write([4]uint32{0, 0, 0, count << 16}) }
	header(3)
	section.write([6]uint32{3, directory | types, 14, directory | groups, 16, directory | versions})
	header(n)
	for i := range n {
		section.write([2]uint32{i + 1, directory | (languages + i*24)})
	}
	header(1)
	section.write([2]uint32{101, directory | (languages + n*24)})
	header(1)
	section.write([2]uint32{1, directory | (languages + (n+1)*24)})
	for i := range n + 2 {
		header(1)
		section.write([2]uint32{0, entries + i*16})
	}
	for _, data := range append(icons, group, versionData()) {
		relocs.write(pe.Reloc{VirtualAddress: uint32(section.Len()), Type: 3}) // IMAGE_REL_AMD64_ADDR32NB
		section.write([4]uint32{payload + uint32(images.Len()), uint32(len(data)), 0, 0})
		images.Write(data)
		images.align()
	}
	section.Write(images.Bytes())
	var out buffer
	name := [8]byte{'.', 'r', 's', 'r', 'c'}
	const raw = 20 + 40
	out.write(pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_AMD64, NumberOfSections: 1,
		PointerToSymbolTable: uint32(raw + section.Len() + relocs.Len()), NumberOfSymbols: 1})
	out.write(pe.SectionHeader32{Name: name, SizeOfRawData: uint32(section.Len()), PointerToRawData: raw,
		PointerToRelocations: uint32(raw + section.Len()), NumberOfRelocations: uint16(n + 2), Characteristics: 0x40000040})
	out.Write(section.Bytes())
	out.Write(relocs.Bytes())
	out.write(pe.COFFSymbol{Name: name, SectionNumber: 1, StorageClass: 3})
	out.write(uint32(4))
	return out
}
func (b *buffer) save(path string) {
	if err := os.WriteFile(path, b.Bytes(), 0644); err != nil {
		panic(err)
	}
}
func main() {
	for _, p := range []string{".cache", "assets"} {
		if err := os.MkdirAll(p, 0755); err != nil {
			panic(err)
		}
	}
	sizes := []int{16, 24, 32, 40, 48, 64, 128, 256}
	var group, ico, images buffer
	var icons [][]byte
	head := [3]uint16{0, 1, uint16(len(sizes))}
	group.write(head)
	ico.write(head)
	for i, n := range sizes {
		c := paint.New(n, n, float64(n)/40)
		ui.Logo(c)
		var data bytes.Buffer
		if err := png.Encode(&data, c.RGBA); err != nil {
			panic(err)
		}
		id := uint16(1 + i)
		icons = append(icons, data.Bytes())
		for _, b := range []*buffer{&group, &ico} {
			b.write([4]byte{byte(n), byte(n), 0, 0})
			b.write([2]uint16{1, 32})
			b.write(uint32(data.Len()))
		}
		group.write(id)
		ico.write(uint32(6 + 16*len(sizes) + images.Len()))
		images.Write(data.Bytes())
	}
	ico.Write(images.Bytes())
	ico.save("assets/LookAwayGo.ico")
	res := iconObject(icons, group.Bytes())
	res.save("cmd/lookawaygo/app_windows_amd64.syso")
	fmt.Println(core.Version)
}
