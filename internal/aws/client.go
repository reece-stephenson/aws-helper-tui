package aws

import (
	"context"
	"sync"

	sdkaws "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	awsec2 "github.com/aws/aws-sdk-go-v2/service/ec2"
	awseks "github.com/aws/aws-sdk-go-v2/service/eks"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

// ClientFactory creates and caches AWS service clients for a given profile/region.
type ClientFactory struct {
	mu      sync.RWMutex
	cfg     sdkaws.Config
	profile string
	region  string
}

// NewClientFactory creates a ClientFactory for the given profile and region.
func NewClientFactory(ctx context.Context, profile, region string) (*ClientFactory, error) {
	cfg, err := loadConfig(ctx, profile, region)
	if err != nil {
		return nil, err
	}
	return &ClientFactory{cfg: cfg, profile: profile, region: region}, nil
}

// SwitchProfile reloads config for a new profile/region.
func (f *ClientFactory) SwitchProfile(ctx context.Context, profile, region string) error {
	cfg, err := loadConfig(ctx, profile, region)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cfg = cfg
	f.profile = profile
	f.region = region
	return nil
}

func loadConfig(ctx context.Context, profile, region string) (sdkaws.Config, error) {
	opts := []func(*config.LoadOptions) error{
		config.WithSharedConfigProfile(profile),
	}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}
	return config.LoadDefaultConfig(ctx, opts...)
}

func (f *ClientFactory) Profile() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.profile
}

func (f *ClientFactory) Region() string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.region
}

func (f *ClientFactory) EC2() *awsec2.Client {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return awsec2.NewFromConfig(f.cfg)
}

func (f *ClientFactory) S3() *awss3.Client {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return awss3.NewFromConfig(f.cfg)
}

func (f *ClientFactory) EKS() *awseks.Client {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return awseks.NewFromConfig(f.cfg)
}
