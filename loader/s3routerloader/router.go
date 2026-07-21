package s3routerloader

import (
	"regexp"
)

type BucketConfig struct {
	Name            string
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
}

type BucketRouter interface {
	ConfigFor(key string) *BucketConfig
	KeyFor(key string) string
	BucketNameFor(key string) string
	Fallbacks() []*BucketConfig
	DefaultConfig() *BucketConfig
	AllConfigs() []*BucketConfig
}

type MatchRule struct {
	Match  string
	Config *BucketConfig
}

type PatternRouter struct {
	pattern       *regexp.Regexp
	bucketGroup   int
	pathGroup     int
	rules         map[string]*BucketConfig
	defaultConfig *BucketConfig
	fallbacks     []*BucketConfig
}

func NewPatternRouter(pattern string, rules []MatchRule, defaultConfig *BucketConfig, fallbacks []*BucketConfig) (*PatternRouter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *PatternRouter) ConfigFor(key string) *BucketConfig { _ = "STUB: not implemented"; return nil }

func (r *PatternRouter) BucketNameFor(key string) string { _ = "STUB: not implemented"; return "" }

func (r *PatternRouter) KeyFor(key string) string { _ = "STUB: not implemented"; return "" }

func (r *PatternRouter) Fallbacks() []*BucketConfig { _ = "STUB: not implemented"; return nil }

func (r *PatternRouter) DefaultConfig() *BucketConfig { _ = "STUB: not implemented"; return nil }

func (r *PatternRouter) AllConfigs() []*BucketConfig { _ = "STUB: not implemented"; return nil }

func (r *PatternRouter) Fallback() string { _ = "STUB: not implemented"; return "" }
