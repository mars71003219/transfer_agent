package main

import (
	"image"
	"image/png"
	"log"
	"os"

	"github.com/nfnt/resize"
)

func main() {
	file, err := os.Open("assets/icons/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		log.Fatal(err)
	}

	// Create 16x16 for tray icon
	icon16 := resize.Resize(16, 16, img, resize.Lanczos3)
	out16, err := os.Create("assets/icons/icon_16.png")
	if err != nil {
		log.Fatal(err)
	}
	png.Encode(out16, icon16)
	out16.Close()
	log.Println("Created 16x16 icon")

	// Create 32x32 for tray icon
	icon32 := resize.Resize(32, 32, img, resize.Lanczos3)
	out32, err := os.Create("assets/icons/icon_32.png")
	if err != nil {
		log.Fatal(err)
	}
	png.Encode(out32, icon32)
	out32.Close()
	log.Println("Created 32x32 icon")

	// Create 48x48 for tray icon
	icon48 := resize.Resize(48, 48, img, resize.Lanczos3)
	out48, err := os.Create("assets/icons/icon_48.png")
	if err != nil {
		log.Fatal(err)
	}
	png.Encode(out48, icon48)
	out48.Close()
	log.Println("Created 48x48 icon")

	log.Println("All tray icons created successfully!")
}
