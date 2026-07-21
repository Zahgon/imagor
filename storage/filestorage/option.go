package filestorage

import (
	"regexp"
	"time"
)

type Option func(h *FileStorage)

func WithPathPrefix(prefix string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithBlacklist(blacklist *regexp.Regexp) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMkdirPermission(perm string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithWritePermission(perm string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSaveErrIfExists(saveErrIfExists bool) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithSafeChars(chars string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithExpiration(exp time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }
