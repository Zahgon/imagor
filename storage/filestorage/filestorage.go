package filestorage

import (
	"context"
	"net/http"
	"os"
	"regexp"
	"time"

	"github.com/cshum/imagor"
	"github.com/cshum/imagor/imagorpath"
)

var dotFileRegex = regexp.MustCompile("/\\.")

type FileStorage struct {
	BaseDir         string
	PathPrefix      string
	Blacklists      []*regexp.Regexp
	MkdirPermission os.FileMode
	WritePermission os.FileMode
	SaveErrIfExists bool
	SafeChars       string
	Expiration      time.Duration

	safeChars imagorpath.SafeChars
}

func New(baseDir string, options ...Option) *FileStorage { _ = "STUB: not implemented"; return nil }

func (s *FileStorage) Path(image string) (string, bool) {
	_ = "STUB: not implemented"
	return "", false
}

func (s *FileStorage) Get(_ *http.Request, image string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *FileStorage) Put(_ context.Context, image string, blob *imagor.Blob) (err error) {
	_ = "STUB: not implemented"
	return nil
}

func (s *FileStorage) Delete(_ context.Context, image string) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *FileStorage) Stat(_ context.Context, image string) (stat *imagor.Stat, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}
