package ui

import "github.com/bbdnet/aws-tui/internal/aws"

// ResourcesLoadedMsg is sent when an async AWS load completes.
type ResourcesLoadedMsg struct {
	Resources []aws.Resource
	ViewID    string
}

// ErrorMsg is sent when an async AWS call fails.
type ErrorMsg struct {
	Err    error
	ViewID string
}

// NavigateMsg is sent by the command palette to switch services.
type NavigateMsg struct {
	Service string
}

// ProfileChangedMsg is sent when the user selects a new profile/region.
type ProfileChangedMsg struct {
	Profile string
	Region  string
}

// PushViewMsg tells the root model to push a new view onto the stack.
type PushViewMsg struct {
	View View
}

// PopViewMsg tells the root model to pop the current view.
type PopViewMsg struct{}

// RegionChangedMsg is sent when the user selects a new region (profile unchanged).
type RegionChangedMsg struct {
	Region string
}
