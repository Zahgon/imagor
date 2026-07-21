package imagor

import "context"

type DetectorRegion struct {
	Left, Top, Right, Bottom float64
	Score                    float64
	Name                     string
}

type Detector interface {
	Startup(ctx context.Context) error
	Detect(ctx context.Context, imagePath string, blob *Blob) ([]DetectorRegion, error)
	Shutdown(ctx context.Context) error
}

type DetectorAdder interface {
	AddDetector(Detector)
}
