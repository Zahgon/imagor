package uploadloader

import (
	"io"
	"net/http"

	"github.com/cshum/imagor"
)

type UploadLoader struct {
	MaxAllowedSize int

	Accept string

	FormFieldName string

	accepts []string
}

func New(options ...Option) *UploadLoader { _ = "STUB: not implemented"; return nil }

func (u *UploadLoader) Get(r *http.Request, key string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *UploadLoader) handleMultipartUpload(r *http.Request) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *UploadLoader) handleRawUpload(r *http.Request) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *UploadLoader) createBlobFromReader(reader io.Reader, size int64, contentType string) (*imagor.Blob, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (u *UploadLoader) validateContentType(contentType string) bool {
	_ = "STUB: not implemented"
	return false
}

func parseContentType(s string) string { _ = "STUB: not implemented"; return "" }
