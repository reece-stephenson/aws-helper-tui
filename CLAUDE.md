# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

Go is installed at `~/go-install/go/bin/go` (not in PATH by default). Use the full path or add it:

```bash
export PATH=$PATH:~/go-install/go/bin

go build ./...                         # compile all packages
go build -o aws-tui ./cmd/aws-tui      # build binary
go run ./cmd/aws-tui                   # run directly
go vet ./...                           # lint
go test ./...                          # run tests
```

## Architecture

Single Bubble Tea `tea.Model` (`RootModel` in `internal/ui/root.go`) owns a navigation stack of `View` interfaces. All UI files share `package ui` to avoid circular imports.

### Layers

```
cmd/aws-tui/main.go          entry point; wires ClientFactory + provider registry
internal/aws/                AWS data layer (package aws)
  provider.go                ResourceProvider interface + Resource type
  client.go                  ClientFactory — profile/region switching via aws-sdk-go-v2
  profiles.go                ~/.aws/config parser
  ec2/ s3/ eks/              service-specific ResourceProvider implementations
internal/ui/                 TUI layer (all package ui)
  root.go                    RootModel (the only tea.Model)
  view.go                    View interface (Init/Update/View/Title/ID)
  stack.go                   navStack (push/pop/peek/replaceTop)
  messages.go                all tea.Msg types (ResourcesLoadedMsg, PushViewMsg, etc.)
  resource_list.go           generic list view wrapping bubbles/table + spinner
  resource_detail.go         detail/describe view wrapping bubbles/viewport
  profile_switcher.go        profile picker overlay
  palette.go                 ':' command palette (textinput)
  statusbar.go               bottom bar: profile · region · keybinding hints
  styles.go                  all Lipgloss colors and styles
  keys.go                    all key.Binding definitions (globalKeys, listKeys, detailKeys)
```

### Key patterns

**Adding a new service**: implement `aws.ResourceProvider` in a new `internal/aws/<service>/` package, then register it in `main.go`'s `registry` map. The generic `ResourceListView` and `ResourceDetailView` handle all rendering automatically.

**Async loading**: `ResourceListView.loadCmd()` runs the AWS call in a goroutine and returns `ResourcesLoadedMsg{ViewID: id}`. Root delegates all messages to `stack.peek()` — views ignore messages with a non-matching ViewID to discard stale results from popped views.

**Drill-down**: when Enter is pressed on a resource with `Children=true`, `ResourceListView` returns a `PushViewMsg{View: NewDescribeListView(...)}`. Root pushes it and calls `Init()` which starts the describe load.

**Profile switch flow**: `'p'` pushes `ProfileSwitcherView` → user selects → `ProfileChangedMsg` → root calls `client.SwitchProfile()` and pops the switcher.

**Command palette**: `':'` shows `Palette` overlay → `NavigateMsg{Service}` → root clears stack, creates new `ResourceListView` from registry.

### Navigation keys

| Key | Action |
|-----|--------|
| `↑/k` `↓/j` | navigate rows |
| `enter` | drill down or open detail |
| `esc` | go back (pop view) |
| `:` | command palette (`:ec2`, `:s3`, `:eks`) |
| `p` | profile switcher |
| `/` | filter list (type to filter by name/ID) |
| `J` | toggle JSON in detail view |
| `ctrl+r` | refresh current list |
| `q` | quit |
