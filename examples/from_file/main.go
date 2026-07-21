package main

import (
	"log"

	"github.com/cshum/vipsgen/vips"
)

func downloadFile(url string, filepath string) error { _ = "STUB: not implemented"; return nil }

func main() {
	err := downloadFile("https://raw.githubusercontent.com/cshum/imagor/master/testdata/dancing-banana.gif", "dancing-banana.gif")
	if err != nil {
		log.Fatalf("Failed to fetch image: %v", err)
	}

	image, err := vips.NewImageFromFile("dancing-banana.gif", &vips.LoadOptions{
		N: -1,
	})
	if err != nil {
		log.Fatalf("Failed to load image: %v", err)
	}
	defer image.Close()
	log.Printf("Loaded image: %s %dx%d\n", image.Format(), image.Width(), image.Height())

	if err = image.ExtractAreaMultiPage(30, 40, 50, 70); err != nil {
		log.Fatalf("Failed to crop image: %v", err)
	}

	if err = image.Flatten(&vips.FlattenOptions{Background: []float64{0, 255, 255}}); err != nil {
		log.Fatalf("Failed to flatten image: %v", err)
	}
	log.Printf("Processed image: %dx%d\n", image.Width(), image.Height())
	err = image.Gifsave("dancing-banana-cropped.gif", nil)
	if err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}
	log.Println("Successfully saved processed images")
}
