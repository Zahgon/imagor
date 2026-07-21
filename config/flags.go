package config

import (
	"net"
)

type CIDRSliceFlag []*net.IPNet

func (s *CIDRSliceFlag) String() string { _ = "STUB: not implemented"; return "" }

func (s *CIDRSliceFlag) Set(value string) error { _ = "STUB: not implemented"; return nil }

func (s *CIDRSliceFlag) Get() any { _ = "STUB: not implemented"; return *new(any) }
