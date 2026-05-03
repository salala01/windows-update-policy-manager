//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	resourceTypeIcon      = 3
	resourceTypeGroupIcon = 14

	appIconResourceID       = 1
	resourceLanguageNeutral = 0

	imageResourceDirectory = 0x80000000
)

type iconImageResource struct {
	width      byte
	height     byte
	colorCount byte
	reserved   byte
	planes     uint16
	bitCount   uint16
	data       []byte
}

type resourceNode struct {
	children map[uint32]*resourceNode
	data     []byte
}

type dataEntryPatch struct {
	offsetToData int
	data         []byte
}

type resourceSection struct {
	buf         bytes.Buffer
	dataEntries []dataEntryPatch
	relocs      []uint32
}

func main() {
	icoPath := flag.String("ico", filepath.Join("assets", "icon.ico"), "ICO file to embed")
	outPath := flag.String("o", "resource_windows_amd64.syso", "output COFF object")
	arch := flag.String("arch", "amd64", "target GOARCH")
	flag.Parse()

	images, err := readIconFile(*icoPath)
	if err != nil {
		fatal(err)
	}

	section, relocs, err := buildResourceSection(images)
	if err != nil {
		fatal(err)
	}

	if err := writeCOFFObject(*outPath, *arch, section, relocs); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func readIconFile(path string) ([]iconImageResource, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) < 6 {
		return nil, fmt.Errorf("%s is too small to be an ICO file", path)
	}
	if binary.LittleEndian.Uint16(data[0:2]) != 0 || binary.LittleEndian.Uint16(data[2:4]) != 1 {
		return nil, fmt.Errorf("%s is not an icon ICO file", path)
	}

	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count == 0 {
		return nil, fmt.Errorf("%s contains no icon images", path)
	}
	if len(data) < 6+count*16 {
		return nil, fmt.Errorf("%s has a truncated ICO directory", path)
	}

	images := make([]iconImageResource, 0, count)
	for i := 0; i < count; i++ {
		entry := data[6+i*16:]
		size := binary.LittleEndian.Uint32(entry[8:12])
		offset := binary.LittleEndian.Uint32(entry[12:16])
		if size == 0 {
			return nil, fmt.Errorf("%s image %d has no data", path, i+1)
		}
		if uint64(offset)+uint64(size) > uint64(len(data)) {
			return nil, fmt.Errorf("%s image %d points outside the file", path, i+1)
		}

		imageData := make([]byte, size)
		copy(imageData, data[offset:offset+size])
		images = append(images, iconImageResource{
			width:      entry[0],
			height:     entry[1],
			colorCount: entry[2],
			reserved:   entry[3],
			planes:     binary.LittleEndian.Uint16(entry[4:6]),
			bitCount:   binary.LittleEndian.Uint16(entry[6:8]),
			data:       imageData,
		})
	}

	return images, nil
}

func buildResourceSection(images []iconImageResource) ([]byte, []uint32, error) {
	root := &resourceNode{}
	iconType := root.child(resourceTypeIcon)
	for i, image := range images {
		iconType.child(uint32(i + 1)).child(resourceLanguageNeutral).data = image.data
	}
	root.child(resourceTypeGroupIcon).child(appIconResourceID).child(resourceLanguageNeutral).data = buildGroupIconData(images)

	section := &resourceSection{}
	if _, err := section.writeDirectory(root); err != nil {
		return nil, nil, err
	}
	section.writeResourceData()
	return section.buf.Bytes(), section.relocs, nil
}

func (node *resourceNode) child(id uint32) *resourceNode {
	if node.children == nil {
		node.children = make(map[uint32]*resourceNode)
	}
	child := node.children[id]
	if child == nil {
		child = &resourceNode{}
		node.children[id] = child
	}
	return child
}

func buildGroupIconData(images []iconImageResource) []byte {
	var buf bytes.Buffer
	writeUint16(&buf, 0)
	writeUint16(&buf, 1)
	writeUint16(&buf, uint16(len(images)))
	for i, image := range images {
		buf.WriteByte(image.width)
		buf.WriteByte(image.height)
		buf.WriteByte(image.colorCount)
		buf.WriteByte(image.reserved)
		writeUint16(&buf, image.planes)
		writeUint16(&buf, image.bitCount)
		writeUint32(&buf, uint32(len(image.data)))
		writeUint16(&buf, uint16(i+1))
	}
	return buf.Bytes()
}

func (section *resourceSection) writeDirectory(node *resourceNode) (uint32, error) {
	if len(node.children) == 0 {
		return 0, errors.New("resource directory has no children")
	}
	if len(node.children) > 0xffff {
		return 0, errors.New("resource directory has too many children")
	}

	section.align(4)
	start := section.buf.Len()
	ids := sortedResourceIDs(node.children)

	writeUint32(&section.buf, 0)
	writeUint32(&section.buf, 0)
	writeUint16(&section.buf, 0)
	writeUint16(&section.buf, 0)
	writeUint16(&section.buf, 0)
	writeUint16(&section.buf, uint16(len(ids)))

	entriesOffset := section.buf.Len()
	for _, id := range ids {
		writeUint32(&section.buf, id)
		writeUint32(&section.buf, 0)
	}

	for i, id := range ids {
		child := node.children[id]
		var entryOffset uint32
		if child.data != nil {
			entryOffset = section.writeDataEntry(child.data)
		} else {
			childOffset, err := section.writeDirectory(child)
			if err != nil {
				return 0, err
			}
			entryOffset = childOffset | imageResourceDirectory
		}
		section.patchUint32(entriesOffset+i*8+4, entryOffset)
	}

	return uint32(start), nil
}

func sortedResourceIDs(children map[uint32]*resourceNode) []uint32 {
	ids := make([]uint32, 0, len(children))
	for id := range children {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (section *resourceSection) writeDataEntry(data []byte) uint32 {
	section.align(4)
	start := section.buf.Len()
	writeUint32(&section.buf, 0)
	writeUint32(&section.buf, uint32(len(data)))
	writeUint32(&section.buf, 0)
	writeUint32(&section.buf, 0)
	section.dataEntries = append(section.dataEntries, dataEntryPatch{offsetToData: start, data: data})
	return uint32(start)
}

func (section *resourceSection) writeResourceData() {
	for _, entry := range section.dataEntries {
		section.align(4)
		dataOffset := section.buf.Len()
		section.patchUint32(entry.offsetToData, uint32(dataOffset))
		section.relocs = append(section.relocs, uint32(entry.offsetToData))
		section.buf.Write(entry.data)
	}
	section.align(4)
}

func (section *resourceSection) align(alignment int) {
	for section.buf.Len()%alignment != 0 {
		section.buf.WriteByte(0)
	}
}

func (section *resourceSection) patchUint32(offset int, value uint32) {
	binary.LittleEndian.PutUint32(section.buf.Bytes()[offset:offset+4], value)
}

func writeCOFFObject(path, arch string, section []byte, relocOffsets []uint32) error {
	machine, relocType, err := coffTarget(arch)
	if err != nil {
		return err
	}
	if len(relocOffsets) > 0xffff {
		return errors.New("too many resource relocations for a COFF object")
	}

	const (
		fileHeaderSize    = 20
		sectionHeaderSize = 40
		relocationSize    = 10
		symbolSize        = 18
		sectionCount      = 1
		symbolCount       = 2
	)

	pointerToRawData := uint32(fileHeaderSize + sectionHeaderSize*sectionCount)
	pointerToRelocations := pointerToRawData + uint32(len(section))
	pointerToSymbolTable := pointerToRelocations + uint32(len(relocOffsets)*relocationSize)

	var buf bytes.Buffer
	writeUint16(&buf, machine)
	writeUint16(&buf, sectionCount)
	writeUint32(&buf, 0)
	writeUint32(&buf, pointerToSymbolTable)
	writeUint32(&buf, symbolCount)
	writeUint16(&buf, 0)
	writeUint16(&buf, 0)

	writeSectionHeader(&buf, ".rsrc", uint32(len(section)), pointerToRawData, pointerToRelocations, uint16(len(relocOffsets)))
	buf.Write(section)
	for _, offset := range relocOffsets {
		writeUint32(&buf, offset)
		writeUint32(&buf, 0)
		writeUint16(&buf, relocType)
	}
	writeSectionSymbol(&buf, ".rsrc", uint32(len(section)), uint16(len(relocOffsets)))
	writeUint32(&buf, 4)

	if buf.Len() != int(pointerToSymbolTable)+symbolSize*symbolCount+4 {
		return errors.New("internal COFF size mismatch")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func coffTarget(arch string) (machine uint16, relocType uint16, err error) {
	switch strings.ToLower(arch) {
	case "amd64", "x86_64":
		return 0x8664, 0x0003, nil // IMAGE_REL_AMD64_ADDR32NB
	case "386", "x86":
		return 0x014c, 0x0007, nil // IMAGE_REL_I386_DIR32NB
	default:
		return 0, 0, fmt.Errorf("unsupported target architecture %q", arch)
	}
}

func writeSectionHeader(buf *bytes.Buffer, name string, size, rawData, relocs uint32, relocationCount uint16) {
	var sectionName [8]byte
	copy(sectionName[:], name)
	buf.Write(sectionName[:])
	writeUint32(buf, 0)
	writeUint32(buf, 0)
	writeUint32(buf, size)
	writeUint32(buf, rawData)
	writeUint32(buf, relocs)
	writeUint32(buf, 0)
	writeUint16(buf, relocationCount)
	writeUint16(buf, 0)
	writeUint32(buf, 0x40300040) // initialized data, 4-byte aligned, read-only in the image
}

func writeSectionSymbol(buf *bytes.Buffer, name string, size uint32, relocationCount uint16) {
	var symbolName [8]byte
	copy(symbolName[:], name)
	buf.Write(symbolName[:])
	writeUint32(buf, 0)
	writeUint16(buf, 1)
	writeUint16(buf, 0)
	buf.WriteByte(3)
	buf.WriteByte(1)

	writeUint32(buf, size)
	writeUint16(buf, relocationCount)
	writeUint16(buf, 0)
	writeUint32(buf, 0)
	writeUint16(buf, 0)
	buf.WriteByte(0)
	buf.WriteByte(0)
	writeUint16(buf, 0)
}

func writeUint16(buf *bytes.Buffer, value uint16) {
	_ = binary.Write(buf, binary.LittleEndian, value)
}

func writeUint32(buf *bytes.Buffer, value uint32) {
	_ = binary.Write(buf, binary.LittleEndian, value)
}
