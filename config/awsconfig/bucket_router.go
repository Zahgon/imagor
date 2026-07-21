package awsconfig

import (
	"github.com/cshum/imagor/loader/s3routerloader"
)

type bucketConfigYAML struct {
	Name            string `yaml:"name"`
	Region          string `yaml:"region"`
	Endpoint        string `yaml:"endpoint"`
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	SessionToken    string `yaml:"session_token"`
}

type bucketRouterConfig struct {
	RoutingPattern  string             `yaml:"routing_pattern"`
	DefaultBucket   bucketConfigYAML   `yaml:"default_bucket"`
	FallbackBuckets []bucketConfigYAML `yaml:"fallback_buckets"`
	Rules           []struct {
		Match  string           `yaml:"match"`
		Bucket bucketConfigYAML `yaml:"bucket"`
	} `yaml:"rules"`
}

func LoadBucketRouterFromYAML(path string) (*s3routerloader.PatternRouter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func toBucketConfig(y *bucketConfigYAML) *s3routerloader.BucketConfig {
	_ = "STUB: not implemented"
	return nil
}
