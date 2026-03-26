# aws-tui Implementation Plan

## Context

Build a k9s-style AWS Terminal UI in Go using Bubble Tea. The tool lets engineers browse EC2, S3, and EKS resources with vim-like keyboard navigation, a command palette (`:service`), and a drill-down model. Initial scope is read-only. Auth via `~/.aws/config` profiles with in-app switching.

---

## Architecture

### Directory Structure

```
aws-tui/
├── cmd/aws-tui/
│   └── main.go                      # Entry: wires ClientFactory, registers providers, starts tea.Program
├── internal/
│   ├── aws/
│   │   ├── provider.go              # ResourceProvider interface + Resource type
│   │   ├── client.go                # ClientFactory (profile/region switching, sdk config)
│   │   ├── profiles.go              # Parses ~/.aws/config → []Profile
│   │   ├── ec2/
│   │   │   ├── provider.go          # EC2 ResourceProvider impl
│   │   │   └── types.go
│   │   ├── s3/
│   │   │   ├── provider.go          # S3 ResourceProvider impl (buckets + objects drill-down)
│   │   │   └── types.go
│   │   └── eks/
│   │       ├── provider.go          # EKS ResourceProvider impl (clusters + nodegroups)
│   │       └── types.go
│   └── ui/
│       ├── root.go                  # RootModel — owns nav stack, routes all messages
│       ├── messages.go              # All tea.Msg types
│       ├── nav/stack.go             # Generic push/pop/peek View stack
│       ├── views/
│       │   ├── view.go              # View interface
│       │   ├── resource_list.go     # Generic async list view (table + spinner)
│       │   ├── resource_detail.go   # Key/value view + 'j' raw JSON toggle (viewport)
│       │   └── profile_switcher.go  # Overlay: pick profile + region
│       ├── palette/palette.go       # ':' command palette (textinput bubble)
│       ├── statusbar/statusbar.go   # Bottom bar: profile · region · keybinding hints
│       ├── styles/styles.go         # All Lipgloss colors/styles in one place
│       └── keys/keys.go             # Global + per-view key.Binding definitions
├── go.mod
└── go.sum
```

### Core Interfaces

```go
// internal/aws/provider.go
type Resource struct {
    ID       string
    Name     string
    Columns  []string       // values for table columns
    Fields   map[string]any // for detail view
    RawJSON  []byte
    Children bool           // true if Enter should drill down
}

type ResourceProvider interface {
    Name() string
    Headers() []string
    List(ctx context.Context) ([]Resource, error)
    Describe(ctx context.Context, id string) ([]Resource, error)
}

// internal/ui/views/view.go
type View interface {
    Init() tea.Cmd
    Update(msg tea.Msg) (View, tea.Cmd)
    View() string
    Title() string
    KeyMap() keys.KeyMap
    ID() string   // UUID for async message routing
}
```

### Message Types (`internal/ui/messages.go`)

```go
type ResourcesLoadedMsg struct { Resources []aws.Resource; ViewID string }
type ErrorMsg           struct { Err error; ViewID string }
type NavigateMsg        struct { Service string }        // from palette
type ProfileChangedMsg  struct { Profile, Region string }
type PushViewMsg        struct { View views.View }
type PopViewMsg         struct{}
```

### Root Model (`internal/ui/root.go`)

Single `tea.Model`. Owns the nav stack. On each `Update`:
1. Handle global keys (`q`, `:`, `p`, `esc`) before delegating
2. Delegate remaining messages to `stack.Peek().Update(msg)`
3. Intercept `PushViewMsg` / `PopViewMsg` / `ProfileChangedMsg` / `NavigateMsg`

`View()` composes: breadcrumb + `stack.Peek().View()` + `statusbar.View()` + optional palette overlay.

### Async Loading Pattern

Each `ResourceListView` has a UUID. `Init()` returns a `tea.Cmd` that calls `provider.List()` in a goroutine and returns `ResourcesLoadedMsg{ViewID: view.id}`. Root model checks `stack.Peek().ID()` before applying — stale messages from popped views are discarded. A `bubbles/spinner` is shown while `loadState == Loading`.

### Key Bindings

| Key | Scope | Action |
|-----|-------|--------|
| `q` / `ctrl+c` | Global | Quit |
| `:` | Global | Open command palette |
| `p` | Global | Profile switcher |
| `r` | Global | Region switcher |
| `esc` / `backspace` | Global | Pop view (back) |
| `↑`/`↓` / `j`/`k` | List view | Navigate rows |
| `enter` | List view | Drill down / open detail |
| `/` | List view | Filter rows |
| `j` | Detail view | Toggle raw JSON |
| `?` | Global | Help overlay |

### Styling (`internal/ui/styles/styles.go`)

```
ColorPrimary   #7DCFFF  cyan   — headers, titles
ColorSecondary #BB9AF7  purple — selected row
ColorMuted     #565F89  gray   — borders, hints
ColorError     #F7768E  red    — stopped/failed
ColorSuccess   #9ECE6A  green  — running/active
ColorWarning   #E0AF68  yellow — pending
```

---

## Service Provider Notes

**EC2** — `List()` calls `DescribeInstances` (paginated). All detail data present in list response; `Children=false`, so Enter pushes `ResourceDetailView` from cached `Resource` with no extra API call.

**S3** — `List()` returns buckets. `Describe(bucket)` calls `ListObjectsV2` (paginated). Two-level drill-down.

**EKS** — `List()` returns clusters. `Describe(cluster)` returns node groups. Pods are deferred (require Kubernetes API / client-go) — show a "use kubectl for pods" note in the detail view at launch.

---

## go.mod Dependencies

```
github.com/charmbracelet/bubbletea
github.com/charmbracelet/bubbles
github.com/charmbracelet/lipgloss
github.com/aws/aws-sdk-go-v2
github.com/aws/aws-sdk-go-v2/config
github.com/aws/aws-sdk-go-v2/service/ec2
github.com/aws/aws-sdk-go-v2/service/s3
github.com/aws/aws-sdk-go-v2/service/eks
github.com/aws/aws-sdk-go-v2/credentials
```

---

## Implementation Phases

### Phase 1 — Skeleton
- `go mod init github.com/yourorg/aws-tui`
- styles, keys, nav stack, View interface
- bare RootModel that renders "hello" and quits on `q`
- **Milestone:** `go run ./cmd/aws-tui` opens and closes cleanly

### Phase 2 — Static List View
- `ResourceListView` with hardcoded fake data
- `statusbar` rendering
- **Milestone:** Scrollable fake EC2 table with status bar

### Phase 3 — AWS Integration
- `profiles.go` parses `~/.aws/config`
- `ClientFactory` wraps aws-sdk-go-v2 config (15s context timeout per call)
- EC2 provider + async loading with spinner
- **Milestone:** Real EC2 instances load from default profile

### Phase 4 — Detail View & Navigation
- `ResourceDetailView` (viewport + JSON toggle)
- Enter → push detail; Esc → pop; breadcrumb rendering
- **Milestone:** Full EC2 browse → describe → back flow

### Phase 5 — Command Palette & Profile Switcher
- `palette.go` (textinput bubble, `:ec2` / `:s3` / `:eks`)
- `profile_switcher.go` overlay
- Service registry map keyed by name string
- **Milestone:** `:eks` switches service; `p` switches profile/region

### Phase 6 — S3 & EKS Providers
- S3: buckets + objects drill-down
- EKS: clusters + nodegroups (pods deferred)
- **Milestone:** All three services browsable end-to-end

### Phase 7 — Polish
- Error view with retry
- Empty state messages
- `/` filter within list view
- Region switcher
- `?` help overlay

---

## Verification

```bash
go build ./cmd/aws-tui        # must compile clean
go vet ./...                  # no issues
go test ./...                 # unit tests for nav stack, message routing, provider mapping

# Manual smoke test (requires valid AWS credentials):
./aws-tui                     # opens TUI on default profile
# ':ec2' → EC2 list loads, Enter on a row shows detail, 'j' toggles JSON, Esc goes back
# ':s3' → bucket list, Enter → object list, Esc back
# ':eks' → cluster list, Enter → nodegroups
# 'p' → profile switcher, pick alternate profile, list reloads
```
