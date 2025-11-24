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

	// Resize to 256x256
	resized := resize.Resize(256, 256, img, resize.Lanczos3)

	out, err := os.Create("assets/icons/icon_256.png")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()

	png.Encode(out, resized)
	log.Println("Icon resized to 256x256")
}
