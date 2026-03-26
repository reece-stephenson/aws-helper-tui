package aws

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"gopkg.in/ini.v1"
)

// Profile represents an AWS named profile.
type Profile struct {
	Name   string
	Region string
}

// LoadProfiles discovers all profiles from the AWS config files and loads their
// configuration via the SDK.
func LoadProfiles(ctx context.Context) ([]Profile, error) {
	names := discoverProfileNames()
	if len(names) == 0 {
		return defaultProfiles(), nil
	}

	var profiles []Profile
	for _, name := range names {
		sc, err := config.LoadSharedConfigProfile(ctx, name)
		if err != nil {
			profiles = append(profiles, Profile{Name: name, Region: "us-east-1"})
			continue
		}
		region := sc.Region
		if region == "" {
			region = "us-east-1"
		}
		profiles = append(profiles, Profile{Name: name, Region: region})
	}
	if len(profiles) == 0 {
		return defaultProfiles(), nil
	}
	return profiles, nil
}

// discoverProfileNames parses the AWS config and credentials files to collect
// all defined profile names. The SDK resolves the actual file paths, respecting
// AWS_CONFIG_FILE and AWS_SHARED_CREDENTIALS_FILE env vars.
func discoverProfileNames() []string {
	files := []string{
		config.DefaultSharedConfigFilename(),
		config.DefaultSharedCredentialsFilename(),
	}

	seen := map[string]bool{}
	var names []string

	for _, path := range files {
		f, err := ini.LoadSources(ini.LoadOptions{IgnoreInlineComment: true}, path)
		if err != nil {
			continue
		}
		for _, section := range f.Sections() {
			name := strings.TrimPrefix(section.Name(), "profile ")
			if name == ini.DefaultSection {
				continue
			}
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	return names
}

func defaultProfiles() []Profile {
	return []Profile{{Name: "default", Region: "us-east-1"}}
}
