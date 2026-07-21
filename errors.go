package imagor

import (
	"fmt"
	"net/http"
	"regexp"

	"github.com/cshum/imagor/imagorpath"
)

var (
	ErrNotFound = NewError("not found", http.StatusNotFound)

	ErrInvalid = NewError("invalid", http.StatusBadRequest)

	ErrMethodNotAllowed = NewError("method not allowed", http.StatusMethodNotAllowed)

	ErrSourceNotAllowed = NewError("http source not allowed", http.StatusForbidden)

	ErrSignatureMismatch = NewError("url signature mismatch", http.StatusForbidden)

	ErrTimeout = NewError("timeout", http.StatusRequestTimeout)

	ErrExpired = NewError("expired", http.StatusGone)

	ErrUnsupportedFormat = NewError("unsupported format", http.StatusNotAcceptable)

	ErrMaxSizeExceeded = NewError("maximum size exceeded", http.StatusBadRequest)

	ErrMaxResolutionExceeded = NewError("maximum resolution exceeded", http.StatusUnprocessableEntity)

	ErrTooManyRequests = NewError("too many requests", http.StatusTooManyRequests)

	ErrInternal = NewError("internal error", http.StatusInternalServerError)
)

const errPrefix = "imagor:"

var errMsgRegexp = regexp.MustCompile(fmt.Sprintf("^%s ([0-9]+) (.*)$", errPrefix))

type ErrForward struct {
	imagorpath.Params
}

func (p ErrForward) Error() string { _ = "STUB: not implemented"; return "" }

type Error struct {
	Message string `json:"message,omitempty"`
	Code    int    `json:"status,omitempty"`
}

type timeoutErr interface {
	Timeout() bool
}

func (e Error) Error() string { _ = "STUB: not implemented"; return "" }

func (e Error) Timeout() bool { _ = "STUB: not implemented"; return false }

func NewError(msg string, code int) Error { _ = "STUB: not implemented"; return *new(Error) }

func NewErrorFromStatusCode(code int) Error { _ = "STUB: not implemented"; return *new(Error) }

func WrapError(err error) Error { _ = "STUB: not implemented"; return *new(Error) }
