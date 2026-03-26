package ec2

import (
	"context"
	"encoding/json"
	"fmt"

	sdkaws "github.com/aws/aws-sdk-go-v2/aws"
	sdkec2 "github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// Provider implements aws.ResourceProvider for EC2 instances.
type Provider struct {
	client *sdkec2.Client
}

func New(client *sdkec2.Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) Name() string { return "ec2" }

func (p *Provider) Headers() []string {
	return []string{"Instance ID", "Name", "State", "Type", "AZ"}
}

func (p *Provider) ChildHeaders() []string { return nil }

func (p *Provider) List(ctx context.Context) ([]aws.Resource, error) {
	paginator := sdkec2.NewDescribeInstancesPaginator(p.client, &sdkec2.DescribeInstancesInput{
		MaxResults: sdkaws.Int32(100),
	})
	var resources []aws.Resource
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("describe instances: %w", err)
		}
		for _, r := range page.Reservations {
			for _, inst := range r.Instances {
				resources = append(resources, instanceToResource(inst))
			}
		}
	}
	return resources, nil
}

func (p *Provider) Describe(ctx context.Context, id string) ([]aws.Resource, error) {
	// EC2 instances have no children; detail data is already in Resource.Fields.
	return nil, nil
}

func instanceToResource(inst types.Instance) aws.Resource {
	id := sdkaws.ToString(inst.InstanceId)
	name := tagValue(inst.Tags, "Name")
	state := ""
	if inst.State != nil {
		state = string(inst.State.Name)
	}
	az := ""
	if inst.Placement != nil {
		az = sdkaws.ToString(inst.Placement.AvailabilityZone)
	}
	instType := string(inst.InstanceType)

	raw, _ := json.Marshal(inst)
	var fields map[string]any
	_ = json.Unmarshal(raw, &fields)

	return aws.Resource{
		ID:      id,
		Name:    name,
		Columns: []string{id, name, state, instType, az},
		Fields:  fields,
		RawJSON: raw,
	}
}

func tagValue(tags []types.Tag, key string) string {
	for _, t := range tags {
		if sdkaws.ToString(t.Key) == key {
			return sdkaws.ToString(t.Value)
		}
	}
	return "-"
}
