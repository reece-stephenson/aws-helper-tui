package aws

import "context"

// Resource is a single item returned by a provider.
type Resource struct {
	ID       string
	Name     string
	Columns  []string       // ordered column values matching provider Headers()
	Fields   map[string]any // key/value for detail view
	RawJSON  []byte         // raw API response for JSON toggle
	Children bool           // true if Enter should drill into children
}

// ResourceProvider is implemented by each AWS service package.
type ResourceProvider interface {
	Name() string
	Headers() []string      // column headers for List() results
	ChildHeaders() []string // column headers for Describe() results (nil if no children)
	List(ctx context.Context) ([]Resource, error)
	Describe(ctx context.Context, id string) ([]Resource, error)
}
