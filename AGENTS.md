# Agents: Mandatory: use td usage --new-session to see open work and view tasks / epics.

# Agents: Mandatory if the human does not provide an existing task for the work you've been asked to start, create a task or tasks with td first and use td to track progress.

## Fork Setup

This is a **fork** of `marcus/sidecar`. The user runs a self-built binary from this fork, not the Homebrew version.

**Remotes:**
- `origin` = `victorstein/sidecar` (the fork — push here)
- `upstream` = `marcus/sidecar` (the original — pull new features from here)

**Branches:**
- `main` — tracks upstream's main
- `beads-plugin` — the working branch with fork-specific changes

### Syncing with upstream

Always sync before starting new work to get the latest features:

```bash
git fetch upstream
git checkout main
git merge upstream/main
git checkout beads-plugin
git merge main
```

If there are conflicts in fork-specific files (especially `internal/app/update.go` for root contexts), resolve them manually — the beads entries in `isRootContext()` need to be preserved.

### After any code change: build and install locally

The user's sidecar binary lives at `$(go env GOPATH)/bin/sidecar` (added to PATH via `~/.zshrc`). After making changes, always rebuild and install:

```bash
# Verify it compiles and passes checks
go build ./... && go vet ./...

# Install the updated binary (user runs this version)
go install -ldflags "-X main.Version=v0.1.0-beads" ./cmd/sidecar
```

The `-beads` suffix distinguishes this fork from the upstream release. Bump the version number for significant changes.

### Pushing changes

Push to the fork's origin, not upstream:

```bash
git push origin beads-plugin
```

## Fork-Specific Changes

These are modifications that exist only in this fork. When syncing with upstream, ensure these survive merges:

1. **Beads plugin** — `internal/plugins/beadsmonitor/` (entire directory). A graph-based issue tracker plugin wrapping the `bd` CLI.
2. **Plugin registration** — `cmd/sidecar/main.go`: `beadsmonitor` import and `registry.Register(beadsmonitor.New())`
3. **Config struct** — `internal/config/config.go`: `BeadsMonitor BeadsMonitorPluginConfig` field + struct + default
4. **Root contexts** — `internal/app/update.go`: `isRootContext()` includes `beads-list`, `beads-detail`, `beads-kanban`, `beads-stats`, `beads-deps`, `beads-init`
5. **State persistence** — `internal/state/state.go`: `BeadsListWidth` field + `GetBeadsListWidth()`/`SetBeadsListWidth()`

### Adding new beads focus contexts

When adding a new view mode or context to the beads plugin, you must also:
- Add it to `FocusContext()` in `internal/plugins/beadsmonitor/commands.go`
- If it's a root view (not a text-input mode), add it to `isRootContext()` in `internal/app/update.go` so global keys like `q` work
- If it's a text-input mode (search, modal, form), ensure `ConsumesTextInput()` returns `true` for it

## Build & Versioning

```bash
# Build
go build ./...

# Run tests
go test ./...

# Install with version (use semantic versioning)
go install -ldflags "-X main.Version=v0.1.0-beads" ./cmd/sidecar

# Tag a release
```

See .claude/skills/release/SKILL.md
Version is set via ldflags at build time. Without it, sidecar shows git revision info.

## Keyboard Shortcut Parity

See .claude/skills/ui-features/SKILL.md

See td-331dbf19 for diff paging implementation.

## Plugin View Rendering

**Critical: Always constrain plugin output height.** The app's header/footer are always visible - plugins must not exceed their allocated height or the header will scroll off-screen.

In `View(width, height int)`:

1. Store dimensions: `p.width, p.height = width, height`
2. Calculate internal layout respecting `height` (e.g., `contentHeight := height - headerLines - footerLines`)
3. Either use `lipgloss.Height(height).Render(content)` to enforce height, or manually limit rendered lines
4. Never rely on the app to truncate - it wraps with Height() but edge cases cause rendering bugs

This bug manifests as "top bar disappears" after state transitions (commits, refreshes, mode switches).

## Footer Hints

**Do NOT render footers in plugin View().** The app renders a unified footer bar using `plugin.Commands()` and keymap bindings. Plugins should:

1. Define commands with short names in `Commands()` method
2. Never render their own footer/hint line - this creates duplicate footers

Keep command names short (1 word preferred) to prevent footer wrapping:

- "Stage" not "Stage file"
- "Diff" not "Show diff"
- "History" not "Show history"

The footer auto-truncates hints that exceed available width.

## Inter-Plugin Communication

Plugins communicate via tea.Msg broadcast - all plugins receive all messages.

**App-level messages** (`internal/app/commands.go`):

- `FocusPluginByIDMsg{PluginID}` - switch focus to a plugin by ID
- `app.FocusPlugin(id)` - helper to create the above

**File browser messages** (`internal/plugins/filebrowser/plugin.go`):

- `NavigateToFileMsg{Path}` - navigate to and preview a file (relative path)

**Usage pattern** (e.g., git → file browser):

```go
func (p *Plugin) openInFileBrowser(path string) tea.Cmd {
    return tea.Batch(
        app.FocusPlugin("file-browser"),
        func() tea.Msg { return filebrowser.NavigateToFileMsg{Path: path} },
    )
}
```

Workspace tmux preview capture cap is configurable via `plugins.workspace.tmuxCaptureMaxBytes` in `~/.config/sidecar/config.json`.
