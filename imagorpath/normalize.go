package imagorpath

import (
	"strings"
)

const upperHex = "0123456789ABCDEF"

type SafeChars interface {
	ShouldEscape(c byte) bool
}

var defaultSafeChars = NewSafeChars("")

func NewSafeChars(safechars string) SafeChars { _ = "STUB: not implemented"; return *new(SafeChars) }

func NewNoopSafeChars() SafeChars { _ = "STUB: not implemented"; return *new(SafeChars) }

type safeChars struct {
	hasCustom bool
	noop      bool
	safeChars map[byte]bool
}

func (s safeChars) ShouldEscape(c byte) bool { _ = "STUB: not implemented"; return false }

func escape(s string, shouldEscape func(c byte) bool) string { _ = "STUB: not implemented"; return "" }

var breaksCleaner = strings.NewReplacer(
	"\r\n", "",
	"\r", "",
	"\n", "",
	"\v", "",
	"\f", "",
	"\u0085", "",
	"\u2028", "",
	"\u2029", "",
)

func Normalize(image string, safeChars SafeChars) string { _ = "STUB: not implemented"; return "" }
