package main

import (
	_ "image/png"
	"log"

	"github.com/cshum/vipsgen/vips"
)

func getBytesFromURL(url string) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func main() {
	buf, err := getBytesFromURL("https://raw.githubusercontent.com/cshum/imagor/master/testdata/gopher.png")
	if err != nil {
		log.Fatalf("Failed to fetch image: %v", err)
	}

	image, err := vips.NewImageFromBuffer(buf, nil)
	if err != nil {
		log.Fatalf("Failed to load image: %v", err)
	}
	defer image.Close()
	log.Printf("Loaded image: %s %dx%d\n", image.Format(), image.Width(), image.Height())
	err = image.Resize(0.5, nil)
	if err != nil {
		log.Fatalf("Failed to resize image: %v", err)
	}
	err = image.Flatten(&vips.FlattenOptions{
		Background: []float64{255, 255, 0},
	})
	if err != nil {
		log.Fatalf("Failed to flatten image: %v", err)
	}
	log.Printf("Processed image: %dx%d\n", image.Width(), image.Height())
	err = image.Jpegsave("gopher.jpg", nil)
	if err != nil {
		log.Fatalf("Failed to save image: %v", err)
	}
	log.Println("Successfully saved processed images")
}
