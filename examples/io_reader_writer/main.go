package main

import (
	"log"
	"net/http"
	"os"

	"github.com/cshum/vipsgen/vips"
)

func main() {

	resp, err := http.Get("https://raw.githubusercontent.com/cshum/imagor/master/testdata/gopher.png")
	if err != nil {
		log.Fatalf("Failed to fetch image: %v", err)
	}
	defer resp.Body.Close()

	source := vips.NewSource(resp.Body)
	defer source.Close()

	image, err := vips.NewThumbnailSource(source, 800, &vips.ThumbnailSourceOptions{
		Height: 1000,
		FailOn: vips.FailOnError,
	})
	if err != nil {
		log.Fatalf("Failed to load image: %v", err)
	}
	defer image.Close()

	log.Printf("Loaded image: %s %dx%d\n", image.Format(), image.Width(), image.Height())

	border := 10
	if err := image.Embed(
		border, border,
		image.Width()+border*2,
		image.Height()+border*2,
		&vips.EmbedOptions{
			Extend:     vips.ExtendBackground,
			Background: []float64{255, 255, 0, 255},
		},
	); err != nil {
		log.Fatalf("Failed to add border: %v", err)
	}

	log.Printf("Processed image: %dx%d\n", image.Width(), image.Height())

	file, err := os.Create("resized-gopher.webp")
	defer file.Close()

	target := vips.NewTarget(file)
	defer target.Close()

	err = image.WebpsaveTarget(target, &vips.WebpsaveTargetOptions{
		Q:              85,
		Effort:         4,
		SmartSubsample: true,
	})
	if err != nil {
		log.Fatalf("Failed to save image as WebP: %v", err)
	}
	log.Println("Successfully saved processed images")
}
