package gcloudstorage

import (
	"time"
)

type Option func(h *GCloudStorage)

func WithBaseDir(baseDir string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithPathPrefix(prefix string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithACL(acl string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSafeChars(chars string) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithExpiration(exp time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }
