package beadsmonitor

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/marcus/sidecar/internal/mouse"
	"github.com/marcus/sidecar/internal/msg"
	"github.com/marcus/sidecar/internal/plugin"
	"github.com/marcus/sidecar/internal/state"
	"github.com/marcus/sidecar/internal/styles"
	"github.com/marcus/sidecar/internal/ui"
)

const (
	pluginID   = "beads-monitor"
	pluginName = "beads"
	pluginIcon = "B"

	dividerWidth = 1

	refreshDebounce = 500 * time.Millisecond
)

// ViewMode represents the current view.
type ViewMode int

const (
	ViewModeList   ViewMode = iota // Two-pane: issue list + detail
	ViewModeKanban                 // Kanban columns by status
	ViewModeStats                  // Stats dashboard
	ViewModeDeps                   // Dependency tree
)

// FocusPane represents which pane is active in list view.
type FocusPane int

const (
	PaneList   FocusPane = iota
	PaneDetail
)

// ModalType represents the active modal.
type ModalType int

const (
	ModalNone ModalType = iota
	ModalInit
	ModalCreate
	ModalUpdate
	ModalClose
	ModalLabel
	ModalFilter
)

// Plugin implements the beads monitor plugin.
type Plugin struct {
	ctx     *plugin.Context
	focused bool
	client  *Client
	watcher *Watcher

	// State flags
	bdInstalled   bool
	bdInitialized bool
	loading       bool
	loadErr       error

	// Dimensions
	width, height int

	// View state
	viewMode   ViewMode
	activePane FocusPane
	listWidth  int

	// Data
	issues         []Issue
	filteredIssues []Issue
	selectedIssue  *Issue
	board          *Board
	stats          *Stats
	depRoots       []*DepNode
	flatDeps       []FlatDepEntry

	// List navigation
	cursor    int
	scrollOff int
	pendingG  bool

	// Kanban navigation
	kanbanCol int
	kanbanRow int

	// Deps navigation
	depsCursor    int
	depsScrollOff int

	// Search
	searchMode    bool
	searchQuery   string
	searchResults []ScoredIssue

	// Filter
	activeFilter Filter

	// Modals
	activeModal ModalType

	// Create modal state
	createTitle       string
	createTypeIdx     int
	createPriorityIdx int
	createAssignee    string
	createDescription string
	createFieldIdx    int // which field is focused in create modal

	// Update modal state
	updateID          string
	updateTitle       string
	updateStatusIdx   int
	updatePriorityIdx int
	updateAssignee    string
	updateTypeIdx     int
	updateFieldIdx    int

	// Close modal state
	closeID     string
	closeReason string

	// Label modal state
	labelID       string
	labelInput    string
	labelExisting []string

	// Filter modal state
	filterStatusIdx   int // -1 = all
	filterTypeIdx     int // -1 = all
	filterPriorityIdx int // -1 = all
	filterFieldIdx    int

	// Mouse
	mouseHandler *mouse.Handler

	// Debounce
	lastRefresh time.Time
}

// New creates a new beads monitor plugin.
func New() *Plugin {
	return &Plugin{
		mouseHandler: mouse.NewHandler(),
	}
}

// ID returns the plugin identifier.
func (p *Plugin) ID() string { return pluginID }

// Name returns the plugin display name.
func (p *Plugin) Name() string { return pluginName }

// Icon returns the plugin icon character.
func (p *Plugin) Icon() string { return pluginIcon }

// Init initializes the plugin with context.
func (p *Plugin) Init(ctx *plugin.Context) error {
	p.ctx = ctx

	// Reset state
	p.issues = nil
	p.filteredIssues = nil
	p.selectedIssue = nil
	p.board = nil
	p.stats = nil
	p.depRoots = nil
	p.flatDeps = nil
	p.cursor = 0
	p.scrollOff = 0
	p.pendingG = false
	p.viewMode = ViewModeList
	p.activePane = PaneList
	p.listWidth = state.GetBeadsListWidth()
	p.loading = false
	p.loadErr = nil
	p.searchMode = false
	p.searchQuery = ""
	p.searchResults = nil
	p.activeFilter = Filter{}
	p.activeModal = ModalNone
	p.kanbanCol = 0
	p.kanbanRow = 0
	p.depsCursor = 0
	p.depsScrollOff = 0

	if p.mouseHandler == nil {
		p.mouseHandler = mouse.NewHandler()
	}

	// Check bd availability
	p.bdInstalled = IsBdInstalled()
	if !p.bdInstalled {
		return nil
	}

	p.client = NewClient(ctx.WorkDir)
	p.bdInitialized = p.client.IsInitialized()
	return nil
}

// Start begins plugin operation.
func (p *Plugin) Start() tea.Cmd {
	if !p.bdInstalled || !p.bdInitialized {
		return nil
	}

	// Start file watcher
	if w, err := NewWatcher(p.client.WorkDir); err == nil {
		p.watcher = w
		go p.watchLoop()
	}

	return p.loadIssues()
}

// Stop cleans up plugin resources.
func (p *Plugin) Stop() {
	if p.watcher != nil {
		p.watcher.Stop()
		p.watcher = nil
	}
}

// watchLoop listens for watcher events and sends WatchEventMsg.
func (p *Plugin) watchLoop() {
	if p.watcher == nil {
		return
	}
	for range p.watcher.Events() {
		// Will be picked up in the next Update cycle
		// We use a tea.Cmd pattern through the program's Send
		// For now, we trigger reload on focus
	}
}

// loadIssues returns a command that loads all issues.
func (p *Plugin) loadIssues() tea.Cmd {
	if p.client == nil {
		return nil
	}

	if p.issues == nil {
		p.loading = true
	}

	epoch := p.ctx.Epoch
	client := p.client
	filter := p.activeFilter

	return func() tea.Msg {
		var f *Filter
		if !filter.IsEmpty() {
			f = &filter
		}
		issues, err := client.List(context.Background(), f)
		return IssuesLoadedMsg{
			Issues: issues,
			Err:    err,
			Epoch:  epoch,
		}
	}
}

// loadIssueDetail loads a single issue detail.
func (p *Plugin) loadIssueDetail(id string) tea.Cmd {
	if p.client == nil {
		return nil
	}
	epoch := p.ctx.Epoch
	client := p.client
	return func() tea.Msg {
		issue, err := client.Show(context.Background(), id)
		return IssueDetailLoadedMsg{
			Issue: issue,
			Err:   err,
			Epoch: epoch,
		}
	}
}

// Update handles messages.
func (p *Plugin) Update(m tea.Msg) (plugin.Plugin, tea.Cmd) {
	switch m := m.(type) {
	case IssuesLoadedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		p.loading = false
		if m.Err != nil {
			p.loadErr = m.Err
			p.ctx.Logger.Error("beads: load failed", "error", m.Err)
			return p, nil
		}
		p.loadErr = nil
		p.issues = m.Issues
		p.applyFilters()
		p.lastRefresh = time.Now()

		// Update selected issue if one was selected
		if p.selectedIssue != nil {
			for i := range p.filteredIssues {
				if p.filteredIssues[i].ID == p.selectedIssue.ID {
					p.selectedIssue = &p.filteredIssues[i]
					break
				}
			}
		}

		// Auto-select first issue if none selected
		if p.selectedIssue == nil && len(p.filteredIssues) > 0 {
			p.selectedIssue = &p.filteredIssues[0]
		}

		// Clamp cursor
		if p.cursor >= len(p.filteredIssues) && len(p.filteredIssues) > 0 {
			p.cursor = len(p.filteredIssues) - 1
		}
		return p, nil

	case IssueDetailLoadedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		if m.Err != nil {
			p.ctx.Logger.Error("beads: show failed", "error", m.Err)
			return p, nil
		}
		p.selectedIssue = m.Issue
		return p, nil

	case IssueCreatedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		if m.Err != nil {
			p.ctx.Logger.Error("beads: create failed", "error", m.Err)
			return p, msg.ShowToast("Create failed: "+m.Err.Error(), 3*time.Second)
		}
		return p, tea.Batch(
			msg.ShowToast("Created: "+m.Issue.Title, 2*time.Second),
			p.loadIssues(),
		)

	case IssueUpdatedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		if m.Err != nil {
			p.ctx.Logger.Error("beads: update failed", "error", m.Err)
			return p, msg.ShowToast("Update failed: "+m.Err.Error(), 3*time.Second)
		}
		return p, tea.Batch(
			msg.ShowToast("Issue updated", 2*time.Second),
			p.loadIssues(),
		)

	case IssueClosedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		if m.Err != nil {
			p.ctx.Logger.Error("beads: close failed", "error", m.Err)
			return p, msg.ShowToast("Close failed: "+m.Err.Error(), 3*time.Second)
		}
		return p, tea.Batch(
			msg.ShowToast("Issue closed", 2*time.Second),
			p.loadIssues(),
		)

	case LabelChangedMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		if m.Err != nil {
			p.ctx.Logger.Error("beads: label failed", "error", m.Err)
			return p, msg.ShowToast("Label failed: "+m.Err.Error(), 3*time.Second)
		}
		return p, tea.Batch(
			msg.ShowToast("Labels updated", 2*time.Second),
			p.loadIssues(),
		)

	case InitCompleteMsg:
		if plugin.IsStale(p.ctx, m) {
			return p, nil
		}
		p.activeModal = ModalNone
		if m.Err != nil {
			p.ctx.Logger.Error("beads: init failed", "error", m.Err)
			return p, msg.ShowToast("Init failed: "+m.Err.Error(), 3*time.Second)
		}
		p.bdInitialized = true
		return p, tea.Batch(
			msg.ShowToast("Beads initialized", 2*time.Second),
			p.loadIssues(),
		)

	case WatchEventMsg:
		// Debounce watch events
		if time.Since(p.lastRefresh) < refreshDebounce {
			return p, nil
		}
		return p, p.loadIssues()

	case plugin.PluginFocusedMsg:
		// Refresh data when plugin gains focus
		if p.bdInstalled && p.bdInitialized {
			return p, p.loadIssues()
		}
		return p, nil

	case tea.WindowSizeMsg:
		p.width = m.Width
		p.height = m.Height
		return p, nil

	case tea.KeyMsg:
		return p.handleKey(m)

	case tea.MouseMsg:
		return p.handleMouse(m)
	}

	return p, nil
}

// applyFilters applies search and filter criteria to issues.
func (p *Plugin) applyFilters() {
	if p.searchMode && p.searchQuery != "" {
		results := FuzzySearch(p.issues, p.searchQuery)
		p.searchResults = results
		p.filteredIssues = make([]Issue, len(results))
		for i, r := range results {
			p.filteredIssues[i] = r.Issue
		}
	} else if !p.activeFilter.IsEmpty() {
		p.filteredIssues = FilterIssues(p.issues, p.activeFilter)
	} else {
		p.filteredIssues = p.issues
	}

	// Invalidate computed views
	p.board = nil
	p.stats = nil
	p.depRoots = nil
	p.flatDeps = nil
}

// getDisplayIssues returns the currently visible issues.
func (p *Plugin) getDisplayIssues() []Issue {
	return p.filteredIssues
}

// getSelectedIssue returns the issue at the current cursor position.
func (p *Plugin) getSelectedIssue() *Issue {
	issues := p.getDisplayIssues()
	if len(issues) == 0 || p.cursor < 0 || p.cursor >= len(issues) {
		return nil
	}
	return &issues[p.cursor]
}

// updateSelectedIssue updates the detail pane selection based on cursor.
func (p *Plugin) updateSelectedIssue() {
	if issue := p.getSelectedIssue(); issue != nil {
		p.selectedIssue = issue
	}
}

// ensureCursorVisible adjusts scrollOff to keep cursor in view.
func (p *Plugin) ensureCursorVisible(viewHeight, listSize int) {
	if p.cursor < 0 {
		p.cursor = 0
	}
	if listSize > 0 && p.cursor >= listSize {
		p.cursor = listSize - 1
	}
	if p.cursor < p.scrollOff {
		p.scrollOff = p.cursor
	}
	if p.cursor >= p.scrollOff+viewHeight {
		p.scrollOff = p.cursor - viewHeight + 1
	}
	if p.scrollOff < 0 {
		p.scrollOff = 0
	}
	maxScroll := listSize - viewHeight
	if maxScroll < 0 {
		maxScroll = 0
	}
	if p.scrollOff > maxScroll {
		p.scrollOff = maxScroll
	}
}

// ensureDepsCursorVisible adjusts depsScrollOff for the deps view.
func (p *Plugin) ensureDepsCursorVisible(viewHeight int) {
	listSize := len(p.flatDeps)
	if p.depsCursor < 0 {
		p.depsCursor = 0
	}
	if listSize > 0 && p.depsCursor >= listSize {
		p.depsCursor = listSize - 1
	}
	if p.depsCursor < p.depsScrollOff {
		p.depsScrollOff = p.depsCursor
	}
	if p.depsCursor >= p.depsScrollOff+viewHeight {
		p.depsScrollOff = p.depsCursor - viewHeight + 1
	}
	if p.depsScrollOff < 0 {
		p.depsScrollOff = 0
	}
	maxScroll := listSize - viewHeight
	if maxScroll < 0 {
		maxScroll = 0
	}
	if p.depsScrollOff > maxScroll {
		p.depsScrollOff = maxScroll
	}
}

// View renders the plugin.
func (p *Plugin) View(width, height int) string {
	p.width = width
	p.height = height

	var content string

	if !p.bdInstalled {
		content = p.renderNotInstalled()
	} else if !p.bdInitialized {
		if p.activeModal == ModalInit {
			content = p.renderInitModal()
		} else {
			content = p.renderNotInitialized()
		}
	} else if p.loading && p.issues == nil {
		content = p.renderLoading()
	} else if p.loadErr != nil {
		content = p.renderError()
	} else {
		// Overlay modal on view if active
		bg := p.renderCurrentView()
		if p.activeModal != ModalNone && p.activeModal != ModalInit {
			modal := p.renderModal()
			if modal != "" {
				content = ui.OverlayModal(bg, modal, width, height)
			} else {
				content = bg
			}
		} else {
			content = bg
		}
	}

	return lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height).Render(content)
}

// renderCurrentView renders the active view mode.
func (p *Plugin) renderCurrentView() string {
	switch p.viewMode {
	case ViewModeKanban:
		return p.renderKanbanView()
	case ViewModeStats:
		return p.renderStatsView()
	case ViewModeDeps:
		return p.renderDepsView()
	default:
		return p.renderListView()
	}
}

// renderNotInstalled shows when bd is not on PATH.
func (p *Plugin) renderNotInstalled() string {
	var s string
	s += styles.Title.Render("Beads") + "\n\n"
	s += styles.Muted.Render("The 'bd' command is not installed.") + "\n\n"
	s += styles.Body.Render("Install beads from:") + "\n"
	s += styles.Code.Render("  https://github.com/steveyegge/beads") + "\n\n"
	s += styles.Muted.Render("After installing, restart sidecar.")
	return s
}

// renderNotInitialized shows when .beads/ doesn't exist.
func (p *Plugin) renderNotInitialized() string {
	var s string
	s += styles.Title.Render("Beads") + "\n\n"
	s += styles.Muted.Render("This project is not initialized for beads.") + "\n\n"
	s += styles.Body.Render("Press ") + styles.Code.Render("Enter") + styles.Body.Render(" to run ") + styles.Code.Render("bd init")
	return s
}

// renderInitModal shows a confirmation for bd init.
func (p *Plugin) renderInitModal() string {
	bg := p.renderNotInitialized()
	var modal string
	modal += styles.Title.Render("Initialize Beads") + "\n\n"
	modal += styles.Body.Render("This will create a .beads/ directory in:") + "\n"
	modal += styles.Code.Render("  "+p.client.WorkDir) + "\n\n"
	modal += styles.Body.Render("Press Enter to confirm, Esc to cancel.")
	return ui.OverlayModal(bg, modal, p.width, p.height)
}

// renderLoading shows a loading indicator.
func (p *Plugin) renderLoading() string {
	var s string
	s += styles.Title.Render("Beads") + "\n\n"
	s += styles.Muted.Render("Loading issues...")
	return s
}

// renderError shows an error message.
func (p *Plugin) renderError() string {
	var s string
	s += styles.Title.Render("Beads") + "\n\n"
	s += styles.StatusDeleted.Render("Error: ")
	s += styles.Muted.Render(p.loadErr.Error())
	return s
}

// IsFocused returns whether the plugin is focused.
func (p *Plugin) IsFocused() bool { return p.focused }

// SetFocused sets the focus state.
func (p *Plugin) SetFocused(f bool) { p.focused = f }

// ConsumesTextInput reports whether the plugin needs text input forwarding.
func (p *Plugin) ConsumesTextInput() bool {
	return p.searchMode || p.activeModal != ModalNone
}

// calculatePaneWidths sets the list and detail pane widths.
func (p *Plugin) calculatePaneWidths() {
	available := p.width - dividerWidth
	if p.listWidth == 0 {
		p.listWidth = available * 35 / 100
	}
	minWidth := 20
	maxWidth := available - 40
	if maxWidth < minWidth {
		maxWidth = minWidth
	}
	if p.listWidth < minWidth {
		p.listWidth = minWidth
	} else if p.listWidth > maxWidth {
		p.listWidth = maxWidth
	}
}

// doInit runs bd init.
func (p *Plugin) doInit() tea.Cmd {
	epoch := p.ctx.Epoch
	client := p.client
	return func() tea.Msg {
		err := client.Init(context.Background())
		return InitCompleteMsg{Err: err, Epoch: epoch}
	}
}

// doCreate creates an issue.
func (p *Plugin) doCreate() tea.Cmd {
	if p.client == nil || p.createTitle == "" {
		return nil
	}

	epoch := p.ctx.Epoch
	client := p.client
	title := p.createTitle
	opts := CreateOptions{
		Type:        AllIssueTypes()[p.createTypeIdx],
		Priority:    p.createPriorityIdx,
		Assignee:    p.createAssignee,
		Description: p.createDescription,
	}

	return func() tea.Msg {
		issue, err := client.Create(context.Background(), title, opts)
		return IssueCreatedMsg{Issue: issue, Err: err, Epoch: epoch}
	}
}

// doUpdate updates an issue.
func (p *Plugin) doUpdate() tea.Cmd {
	if p.client == nil || p.updateID == "" {
		return nil
	}

	epoch := p.ctx.Epoch
	client := p.client
	id := p.updateID
	statuses := AllStatuses()
	types := AllIssueTypes()
	opts := UpdateOptions{
		Title:    &p.updateTitle,
		Status:   &statuses[p.updateStatusIdx],
		Priority: &p.updatePriorityIdx,
		Assignee: &p.updateAssignee,
		Type:     &types[p.updateTypeIdx],
	}

	return func() tea.Msg {
		err := client.Update(context.Background(), id, opts)
		return IssueUpdatedMsg{Err: err, Epoch: epoch}
	}
}

// doClose closes an issue.
func (p *Plugin) doClose() tea.Cmd {
	if p.client == nil || p.closeID == "" {
		return nil
	}

	epoch := p.ctx.Epoch
	client := p.client
	id := p.closeID
	reason := p.closeReason

	return func() tea.Msg {
		err := client.Close(context.Background(), id, reason)
		return IssueClosedMsg{Err: err, Epoch: epoch}
	}
}

// doAddLabel adds a label to an issue.
func (p *Plugin) doAddLabel() tea.Cmd {
	if p.client == nil || p.labelID == "" || p.labelInput == "" {
		return nil
	}

	epoch := p.ctx.Epoch
	client := p.client
	id := p.labelID
	label := p.labelInput

	return func() tea.Msg {
		err := client.AddLabel(context.Background(), id, label)
		return LabelChangedMsg{Err: err, Epoch: epoch}
	}
}

// doRemoveLabel removes a label from an issue.
func (p *Plugin) doRemoveLabel(label string) tea.Cmd {
	if p.client == nil || p.labelID == "" || label == "" {
		return nil
	}

	epoch := p.ctx.Epoch
	client := p.client
	id := p.labelID
	l := label

	return func() tea.Msg {
		err := client.RemoveLabel(context.Background(), id, l)
		return LabelChangedMsg{Err: err, Epoch: epoch}
	}
}

// statusToIdx maps a status to its index in AllStatuses().
func statusToIdx(s Status) int {
	for i, st := range AllStatuses() {
		if st == s {
			return i
		}
	}
	return 0
}

// typeToIdx maps an issue type to its index in AllIssueTypes().
func typeToIdx(t IssueType) int {
	for i, it := range AllIssueTypes() {
		if it == t {
			return i
		}
	}
	return 0
}

// openCreateModal opens the create issue modal.
func (p *Plugin) openCreateModal() {
	p.activeModal = ModalCreate
	p.createTitle = ""
	p.createTypeIdx = 0
	p.createPriorityIdx = 2 // Medium
	p.createAssignee = ""
	p.createDescription = ""
	p.createFieldIdx = 0
}

// openUpdateModal opens the update modal for the selected issue.
func (p *Plugin) openUpdateModal() {
	issue := p.getSelectedIssue()
	if issue == nil {
		return
	}
	p.activeModal = ModalUpdate
	p.updateID = issue.ID
	p.updateTitle = issue.Title
	p.updateStatusIdx = statusToIdx(issue.Status)
	p.updatePriorityIdx = issue.Priority
	p.updateAssignee = issue.Assignee
	p.updateTypeIdx = typeToIdx(issue.IssueType)
	p.updateFieldIdx = 0
}

// openCloseModal opens the close issue modal.
func (p *Plugin) openCloseModal() {
	issue := p.getSelectedIssue()
	if issue == nil {
		return
	}
	p.activeModal = ModalClose
	p.closeID = issue.ID
	p.closeReason = ""
}

// openLabelModal opens the label management modal.
func (p *Plugin) openLabelModal() {
	issue := p.getSelectedIssue()
	if issue == nil {
		return
	}
	p.activeModal = ModalLabel
	p.labelID = issue.ID
	p.labelInput = ""
	p.labelExisting = make([]string, len(issue.Labels))
	copy(p.labelExisting, issue.Labels)
}

// openFilterModal opens the filter modal.
func (p *Plugin) openFilterModal() {
	p.activeModal = ModalFilter
	p.filterFieldIdx = 0
	// Initialize from current filter
	if p.activeFilter.Status != nil {
		p.filterStatusIdx = statusToIdx(*p.activeFilter.Status) + 1 // +1 because 0 = "All"
	} else {
		p.filterStatusIdx = 0
	}
	if p.activeFilter.Type != nil {
		p.filterTypeIdx = typeToIdx(*p.activeFilter.Type) + 1
	} else {
		p.filterTypeIdx = 0
	}
	if p.activeFilter.Priority != nil {
		p.filterPriorityIdx = *p.activeFilter.Priority + 1
	} else {
		p.filterPriorityIdx = 0
	}
}

// formatShortTime formats a time as a relative or short date string.
func formatShortTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)
	switch {
	case diff < time.Minute:
		return "just now"
	case diff < time.Hour:
		m := int(diff.Minutes())
		return fmt.Sprintf("%dm ago", m)
	case diff < 24*time.Hour:
		h := int(diff.Hours())
		return fmt.Sprintf("%dh ago", h)
	case diff < 7*24*time.Hour:
		d := int(diff.Hours() / 24)
		return fmt.Sprintf("%dd ago", d)
	default:
		return t.Format("Jan 2")
	}
}
