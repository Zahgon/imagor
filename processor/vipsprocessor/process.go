package vipsprocessor

import (
	"context"

	"github.com/cshum/imagor"
	"github.com/cshum/imagor/imagorpath"
	"github.com/cshum/vipsgen/vips"
)

var imageTypeMap = map[string]vips.ImageType{
	"gif":  vips.ImageTypeGif,
	"jpeg": vips.ImageTypeJpeg,
	"jpg":  vips.ImageTypeJpeg,
	"pdf":  vips.ImageTypePdf,
	"png":  vips.ImageTypePng,
	"svg":  vips.ImageTypeSvg,
	"tiff": vips.ImageTypeTiff,
	"webp": vips.ImageTypeWebp,
	"heif": vips.ImageTypeHeif,
	"bmp":  vips.ImageTypeBmp,
	"avif": vips.ImageTypeAvif,
	"jp2":  vips.ImageTypeJp2k,
	"jxl":  vips.ImageTypeJxl,
}

func IsAnimationSupported(imageType vips.ImageType) bool { _ = "STUB: not implemented"; return false }

type exportParams struct {
	format            vips.ImageType
	fallback          vips.ImageType
	quality           int
	compression       int
	bitdepth          int
	palette           bool
	stripColorProfile bool
	stripMetadata     bool
	lossless          bool
	maxBytes          int
}

func (v *Processor) Process(
	ctx context.Context, blob *imagor.Blob, p imagorpath.Params, load imagor.LoadFunc,
) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) extractExportParams(p imagorpath.Params, blob *imagor.Blob, img *vips.Image) *exportParams {
	_ = "STUB: not implemented"
	return nil
}

func (v *Processor) applyAutoFormatFallback(img *vips.Image, params *exportParams) {
	_ = "STUB: not implemented"
	return
}

func (v *Processor) loadAndProcess(
	ctx context.Context, blob *imagor.Blob, p imagorpath.Params, load imagor.LoadFunc,
) (*vips.Image, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (v *Processor) applyTransformations(
	ctx context.Context, img *vips.Image, p imagorpath.Params, load imagor.LoadFunc, thumbnail, stretch, upscale bool, focalRects []focal,
) error {
	_ = "STUB: not implemented"
	return nil
}

type MetaRegion struct {
	Left   int     `json:"left"`
	Top    int     `json:"top"`
	Right  int     `json:"right"`
	Bottom int     `json:"bottom"`
	Score  float64 `json:"score,omitempty"`
	Name   string  `json:"name,omitempty"`
}

type Metadata struct {
	Format          string            `json:"format"`
	ContentType     string            `json:"content_type"`
	Width           int               `json:"width"`
	Height          int               `json:"height"`
	Orientation     int               `json:"orientation"`
	Pages           int               `json:"pages"`
	Bands           int               `json:"bands"`
	Exif            map[string]string `json:"exif"`
	DetectedRegions []MetaRegion      `json:"detected_regions,omitempty"`
	BlurHash        string            `json:"blurhash,omitempty"`
	ThumbHash       string            `json:"thumbhash,omitempty"`
	AverageColor    *AvgColor         `json:"average_color,omitempty"`
}

type AvgColor struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}

func metadata(img *vips.Image, format vips.ImageType, stripExif bool, regions []imagor.DetectorRegion) *Metadata {
	_ = "STUB: not implemented"
	return nil
}

func supportedSaveFormat(format vips.ImageType) vips.ImageType {
	_ = "STUB: not implemented"
	return *new(vips.ImageType)
}

func (v *Processor) export(
	image *vips.Image, format vips.ImageType, compression int, quality int, palette bool, bitdepth int, stripMetadata bool, lossless bool,
) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func argSplit(r rune) bool { _ = "STUB: not implemented"; return false }

type focal struct {
	Left   float64
	Right  float64
	Top    float64
	Bottom float64
}

func parseFocalPoint(focalRects ...focal) (focalX, focalY float64) {
	_ = "STUB: not implemented"
	return 0, 0
}

func findTrim(
	_ context.Context, img *vips.Image, pos string, tolerance int,
) (l, t, w, h int, err error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, 0, nil
}

func (v *Processor) detectRegions(ctx context.Context, img *vips.Image, imagePath string) []imagor.DetectorRegion {
	_ = "STUB: not implemented"
	return nil
}
