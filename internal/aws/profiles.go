package aws

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Profile represents an AWS named profile from ~/.aws/config.
type Profile struct {
	Name   string
	Region string
}

// LoadProfiles parses ~/.aws/config and returns all defined profiles.
func LoadProfiles() ([]Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return defaultProfiles(), nil
	}
	f, err := os.Open(filepath.Join(home, ".aws", "config"))
	if err != nil {
		return defaultProfiles(), nil
	}
	defer f.Close()

	var profiles []Profile
	var current *Profile

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil {
				profiles = append(profiles, *current)
			}
			section := line[1 : len(line)-1]
			name := strings.TrimPrefix(section, "profile ")
			current = &Profile{Name: name, Region: "us-east-1"}
			continue
		}
		if current == nil {
			continue
		}
		if k, v, ok := parseKV(line); ok && k == "region" {
			current.Region = v
		}
	}
	if current != nil {
		profiles = append(profiles, *current)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		return defaultProfiles(), nil
	}
	return profiles, nil
}

func parseKV(line string) (string, string, bool) {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}

func defaultProfiles() []Profile {
	return []Profile{{Name: "default", Region: "us-east-1"}}
}
