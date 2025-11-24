package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"log"
	"os"

	"github.com/nfnt/resize"
)

// ICO file format structures
type ICONDIR struct {
	Reserved uint16
	Type     uint16
	Count    uint16
}

type ICONDIRENTRY struct {
	Width       uint8
	Height      uint8
	ColorCount  uint8
	Reserved    uint8
	Planes      uint16
	BitCount    uint16
	BytesInRes  uint32
	ImageOffset uint32
}

func main() {
	// Load original image
	file, err := os.Open("assets/icons/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Fatal(err)
	}

	// Create ICO file with multiple sizes
	sizes := []uint{16, 32, 48}

	var pngBuffers [][]byte
	for _, size := range sizes {
		resized := resize.Resize(size, size, img, resize.Lanczos3)

		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			log.Fatal(err)
		}
		pngBuffers = append(pngBuffers, buf.Bytes())
	}

	// Create ICO file
	icoFile, err := os.Create("assets/icons/tray_icon.ico")
	if err != nil {
		log.Fatal(err)
	}
	defer icoFile.Close()

	// Write ICONDIR header
	header := ICONDIR{
		Reserved: 0,
		Type:     1, // 1 for icon
		Count:    uint16(len(sizes)),
	}
	binary.Write(icoFile, binary.LittleEndian, header)

	// Calculate offsets
	offset := uint32(6 + len(sizes)*16) // Header + directory entries

	// Write ICONDIRENTRY for each image
	for i, size := range sizes {
		entry := ICONDIRENTRY{
			Width:       uint8(size),
			Height:      uint8(size),
			ColorCount:  0, // 0 for PNG
			Reserved:    0,
			Planes:      1,
			BitCount:    32,
			BytesInRes:  uint32(len(pngBuffers[i])),
			ImageOffset: offset,
		}
		binary.Write(icoFile, binary.LittleEndian, entry)
		offset += uint32(len(pngBuffers[i]))
	}

	// Write PNG data
	for _, pngData := range pngBuffers {
		icoFile.Write(pngData)
	}

	log.Println("ICO file created successfully: assets/icons/tray_icon.ico")
}
