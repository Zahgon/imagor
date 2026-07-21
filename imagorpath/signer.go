package imagorpath

import (
	"hash"
)

type Signer interface {
	Sign(path string) string
}

func NewDefaultSigner(secret string) Signer { _ = "STUB: not implemented"; return *new(Signer) }

func NewHMACSigner(alg func() hash.Hash, truncate int, secret string) Signer {
	_ = "STUB: not implemented"
	return *new(Signer)
}

type hmacSigner struct {
	alg      func() hash.Hash
	truncate int
	secret   []byte
}

func (s *hmacSigner) Sign(path string) string { _ = "STUB: not implemented"; return "" }
