package aws

import (
	"bufio"
	"context"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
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

// discoverProfileNames reads the AWS config and credentials file headers to
// collect all defined profile names. The SDK is used to resolve the actual
// file paths, respecting AWS_CONFIG_FILE and AWS_SHARED_CREDENTIALS_FILE env vars.
func discoverProfileNames() []string {
	files := []string{
		config.DefaultSharedConfigFilename(),
		config.DefaultSharedCredentialsFilename(),
	}

	seen := map[string]bool{}
	var names []string

	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
				continue
			}
			section := line[1 : len(line)-1]
			name := strings.TrimPrefix(section, "profile ")
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
		f.Close()
	}
	return names
}

func defaultProfiles() []Profile {
	return []Profile{{Name: "default", Region: "us-east-1"}}
}
