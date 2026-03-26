package eks

import (
	"context"
	"encoding/json"
	"fmt"

	sdkaws "github.com/aws/aws-sdk-go-v2/aws"
	sdkeks "github.com/aws/aws-sdk-go-v2/service/eks"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// Provider implements aws.ResourceProvider for EKS clusters and node groups.
type Provider struct {
	client *sdkeks.Client
}

func New(client *sdkeks.Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) Name() string { return "eks" }

func (p *Provider) Headers() []string {
	return []string{"Cluster Name", "Status", "K8s Version", "Endpoint"}
}

func (p *Provider) ChildHeaders() []string {
	return []string{"Nodegroup", "Status", "Instance Type", "Desired"}
}

func (p *Provider) List(ctx context.Context) ([]aws.Resource, error) {
	var clusterNames []string
	paginator := sdkeks.NewListClustersPaginator(p.client, &sdkeks.ListClustersInput{})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list clusters: %w", err)
		}
		clusterNames = append(clusterNames, page.Clusters...)
	}

	var resources []aws.Resource
	for _, name := range clusterNames {
		out, err := p.client.DescribeCluster(ctx, &sdkeks.DescribeClusterInput{
			Name: sdkaws.String(name),
		})
		if err != nil {
			resources = append(resources, aws.Resource{
				ID:       name,
				Name:     name,
				Columns:  []string{name, "error", "-", "-"},
				Children: true,
			})
			continue
		}
		cluster := out.Cluster
		status := string(cluster.Status)
		version := sdkaws.ToString(cluster.Version)
		endpoint := sdkaws.ToString(cluster.Endpoint)
		if len(endpoint) > 40 {
			endpoint = endpoint[:40] + "…"
		}

		raw, _ := json.Marshal(cluster)
		var fields map[string]any
		_ = json.Unmarshal(raw, &fields)

		resources = append(resources, aws.Resource{
			ID:       name,
			Name:     name,
			Columns:  []string{name, status, version, endpoint},
			Fields:   fields,
			RawJSON:  raw,
			Children: true,
		})
	}
	return resources, nil
}

func (p *Provider) Describe(ctx context.Context, clusterName string) ([]aws.Resource, error) {
	var ngNames []string
	paginator := sdkeks.NewListNodegroupsPaginator(p.client, &sdkeks.ListNodegroupsInput{
		ClusterName: sdkaws.String(clusterName),
	})
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list nodegroups for %s: %w", clusterName, err)
		}
		ngNames = append(ngNames, page.Nodegroups...)
	}

	var resources []aws.Resource
	for _, ngName := range ngNames {
		out, err := p.client.DescribeNodegroup(ctx, &sdkeks.DescribeNodegroupInput{
			ClusterName:   sdkaws.String(clusterName),
			NodegroupName: sdkaws.String(ngName),
		})
		if err != nil {
			resources = append(resources, aws.Resource{
				ID:      ngName,
				Name:    ngName,
				Columns: []string{ngName, "error", "-", "-"},
			})
			continue
		}
		ng := out.Nodegroup
		status := string(ng.Status)
		nodeType := "-"
		if len(ng.InstanceTypes) > 0 {
			nodeType = ng.InstanceTypes[0]
		}
		desired := "-"
		if ng.ScalingConfig != nil && ng.ScalingConfig.DesiredSize != nil {
			desired = fmt.Sprintf("%d", *ng.ScalingConfig.DesiredSize)
		}

		raw, _ := json.Marshal(ng)
		var fields map[string]any
		_ = json.Unmarshal(raw, &fields)

		resources = append(resources, aws.Resource{
			ID:      ngName,
			Name:    ngName,
			Columns: []string{ngName, status, nodeType, desired},
			Fields:  fields,
			RawJSON: raw,
		})
	}
	return resources, nil
}
