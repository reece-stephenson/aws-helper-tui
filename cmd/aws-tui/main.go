package main

import (
	"context"
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/bbdnet/aws-tui/internal/aws"
	awsec2 "github.com/bbdnet/aws-tui/internal/aws/ec2"
	awseks "github.com/bbdnet/aws-tui/internal/aws/eks"
	awss3 "github.com/bbdnet/aws-tui/internal/aws/s3"
	"github.com/bbdnet/aws-tui/internal/ui"
)

func main() {
	ctx := context.Background()

	profiles, err := aws.LoadProfiles(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load AWS profiles: %v\n", err)
		os.Exit(1)
	}

	profile := profiles[0]

	client, err := aws.NewClientFactory(ctx, profile.Name, profile.Region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create AWS client: %v\n", err)
		os.Exit(1)
	}

	registry := map[string]ui.ProviderFactory{
		"ec2": func() aws.ResourceProvider { return awsec2.New(client.EC2()) },
		"s3":  func() aws.ResourceProvider { return awss3.New(client.S3()) },
		"eks": func() aws.ResourceProvider { return awseks.New(client.EKS()) },
	}

	model := ui.New(client, profiles, registry, "ec2")

	p := tea.NewProgram(model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		log.Fatalf("error running program: %v", err)
	}
}
