package s3

import (
	"context"
	"encoding/json"
	"fmt"

	sdkaws "github.com/aws/aws-sdk-go-v2/aws"
	sdks3 "github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/bbdnet/aws-tui/internal/aws"
)

// Provider implements aws.ResourceProvider for S3 buckets and objects.
type Provider struct {
	client *sdks3.Client
}

func New(client *sdks3.Client) *Provider {
	return &Provider{client: client}
}

func (p *Provider) Name() string { return "s3" }

func (p *Provider) Headers() []string {
	return []string{"Bucket Name", "Created"}
}

func (p *Provider) ChildHeaders() []string {
	return []string{"Object Key", "Size (bytes)", "Last Modified"}
}

func (p *Provider) List(ctx context.Context) ([]aws.Resource, error) {
	out, err := p.client.ListBuckets(ctx, &sdks3.ListBucketsInput{})
	if err != nil {
		return nil, fmt.Errorf("list buckets: %w", err)
	}
	var resources []aws.Resource
	for _, b := range out.Buckets {
		name := sdkaws.ToString(b.Name)
		created := ""
		if b.CreationDate != nil {
			created = b.CreationDate.Format("2006-01-02")
		}
		raw, _ := json.Marshal(b)
		var fields map[string]any
		_ = json.Unmarshal(raw, &fields)
		resources = append(resources, aws.Resource{
			ID:       name,
			Name:     name,
			Columns:  []string{name, created},
			Fields:   fields,
			RawJSON:  raw,
			Children: true,
		})
	}
	return resources, nil
}

func (p *Provider) Describe(ctx context.Context, bucket string) ([]aws.Resource, error) {
	paginator := sdks3.NewListObjectsV2Paginator(p.client, &sdks3.ListObjectsV2Input{
		Bucket: sdkaws.String(bucket),
	})
	var resources []aws.Resource
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("list objects in %s: %w", bucket, err)
		}
		for _, obj := range page.Contents {
			key := sdkaws.ToString(obj.Key)
			size := fmt.Sprintf("%d", sdkaws.ToInt64(obj.Size))
			lastMod := ""
			if obj.LastModified != nil {
				lastMod = obj.LastModified.Format("2006-01-02 15:04")
			}
			raw, _ := json.Marshal(obj)
			var fields map[string]any
			_ = json.Unmarshal(raw, &fields)
			resources = append(resources, aws.Resource{
				ID:      key,
				Name:    key,
				Columns: []string{key, size, lastMod},
				Fields:  fields,
				RawJSON: raw,
			})
		}
	}
	return resources, nil
}
