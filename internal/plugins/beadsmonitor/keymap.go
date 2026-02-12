package beadsmonitor

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/marcus/sidecar/internal/plugin"
)

// handleKey processes keyboard input.
func (p *Plugin) handleKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	// Handle not-initialized state
	if !p.bdInstalled {
		return p, nil
	}
	if !p.bdInitialized {
		return p.handleUninitializedKey(msg)
	}

	// Handle modal input first
	if p.activeModal != ModalNone {
		return p.handleModalKey(msg)
	}

	// Handle search mode
	if p.searchMode {
		return p.handleSearchKey(msg)
	}

	// Dispatch to view-specific handler
	switch p.viewMode {
	case ViewModeKanban:
		return p.handleKanbanKey(msg)
	case ViewModeStats:
		return p.handleStatsKey(msg)
	case ViewModeDeps:
		return p.handleDepsKey(msg)
	default:
		return p.handleListKey(msg)
	}
}

// handleUninitializedKey handles keys when project is not initialized.
func (p *Plugin) handleUninitializedKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if p.activeModal == ModalInit {
			return p, p.doInit()
		}
		p.activeModal = ModalInit
		return p, nil
	case "esc":
		if p.activeModal == ModalInit {
			p.activeModal = ModalNone
		}
		return p, nil
	}
	return p, nil
}

// handleListKey handles keys in list view mode.
func (p *Plugin) handleListKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	key := msg.String()
	issues := p.getDisplayIssues()

	// Handle g g sequence
	if p.pendingG {
		p.pendingG = false
		if key == "g" {
			p.cursor = 0
			p.scrollOff = 0
			p.updateSelectedIssue()
			return p, nil
		}
	}

	switch key {
	case "j", "down":
		if p.cursor < len(issues)-1 {
			p.cursor++
			p.updateSelectedIssue()
		}
	case "k", "up":
		if p.cursor > 0 {
			p.cursor--
			p.updateSelectedIssue()
		}
	case "g":
		p.pendingG = true
	case "G":
		if len(issues) > 0 {
			p.cursor = len(issues) - 1
			p.updateSelectedIssue()
		}
	case "tab":
		if p.activePane == PaneList {
			p.activePane = PaneDetail
		} else {
			p.activePane = PaneList
		}
	case "enter":
		// Load full detail for selected issue
		if issue := p.getSelectedIssue(); issue != nil {
			return p, p.loadIssueDetail(issue.ID)
		}
	case "n":
		p.openCreateModal()
	case "u":
		p.openUpdateModal()
	case "c":
		p.openCloseModal()
	case "L":
		p.openLabelModal()
	case "/":
		p.searchMode = true
		p.searchQuery = ""
	case "f":
		p.openFilterModal()
	case "F":
		p.activeFilter = Filter{}
		p.applyFilters()
	case "r":
		return p, p.loadIssues()
	case "1":
		// Already in list view
	case "2":
		p.viewMode = ViewModeKanban
		p.board = nil
	case "3":
		p.viewMode = ViewModeStats
		p.stats = nil
	case "4":
		p.viewMode = ViewModeDeps
		p.depRoots = nil
		p.flatDeps = nil
	case "esc":
		// Clear search/filter
		if p.searchQuery != "" {
			p.searchQuery = ""
			p.searchMode = false
			p.applyFilters()
		} else if !p.activeFilter.IsEmpty() {
			p.activeFilter = Filter{}
			p.applyFilters()
		}
	}
	return p, nil
}

// handleKanbanKey handles keys in kanban view mode.
func (p *Plugin) handleKanbanKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	if p.board == nil {
		p.board = BuildBoard(p.filteredIssues)
	}

	switch msg.String() {
	case "h", "left":
		if p.kanbanCol > 0 {
			p.kanbanCol--
			p.kanbanRow = 0
		}
	case "l", "right":
		if p.kanbanCol < len(p.board.Columns)-1 {
			p.kanbanCol++
			p.kanbanRow = 0
		}
	case "j", "down":
		col := p.board.Columns[p.kanbanCol]
		if p.kanbanRow < len(col.Issues)-1 {
			p.kanbanRow++
		}
	case "k", "up":
		if p.kanbanRow > 0 {
			p.kanbanRow--
		}
	case "enter":
		col := p.board.Columns[p.kanbanCol]
		if p.kanbanRow < len(col.Issues) {
			issue := col.Issues[p.kanbanRow]
			return p, p.loadIssueDetail(issue.ID)
		}
	case "n":
		p.openCreateModal()
	case "u":
		// Select issue from kanban for update
		col := p.board.Columns[p.kanbanCol]
		if p.kanbanRow < len(col.Issues) {
			p.selectedIssue = &col.Issues[p.kanbanRow]
			p.openUpdateModal()
		}
	case "r":
		return p, p.loadIssues()
	case "1":
		p.viewMode = ViewModeList
	case "2":
		// Already in kanban
	case "3":
		p.viewMode = ViewModeStats
		p.stats = nil
	case "4":
		p.viewMode = ViewModeDeps
		p.depRoots = nil
		p.flatDeps = nil
	}
	return p, nil
}

// handleStatsKey handles keys in stats view mode.
func (p *Plugin) handleStatsKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "r":
		return p, p.loadIssues()
	case "1":
		p.viewMode = ViewModeList
	case "2":
		p.viewMode = ViewModeKanban
		p.board = nil
	case "3":
		// Already in stats
	case "4":
		p.viewMode = ViewModeDeps
		p.depRoots = nil
		p.flatDeps = nil
	}
	return p, nil
}

// handleDepsKey handles keys in deps view mode.
func (p *Plugin) handleDepsKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	key := msg.String()

	// Handle g g sequence
	if p.pendingG {
		p.pendingG = false
		if key == "g" {
			p.depsCursor = 0
			p.depsScrollOff = 0
			return p, nil
		}
	}

	switch key {
	case "j", "down":
		if p.depsCursor < len(p.flatDeps)-1 {
			p.depsCursor++
		}
	case "k", "up":
		if p.depsCursor > 0 {
			p.depsCursor--
		}
	case "g":
		p.pendingG = true
	case "G":
		if len(p.flatDeps) > 0 {
			p.depsCursor = len(p.flatDeps) - 1
		}
	case "enter":
		if p.depsCursor < len(p.flatDeps) {
			issue := p.flatDeps[p.depsCursor].Issue
			return p, p.loadIssueDetail(issue.ID)
		}
	case "/":
		p.searchMode = true
		p.searchQuery = ""
	case "r":
		return p, p.loadIssues()
	case "1":
		p.viewMode = ViewModeList
	case "2":
		p.viewMode = ViewModeKanban
		p.board = nil
	case "3":
		p.viewMode = ViewModeStats
		p.stats = nil
	case "4":
		// Already in deps
	}
	return p, nil
}

// handleSearchKey handles keys in search mode.
func (p *Plugin) handleSearchKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "esc":
		p.searchMode = false
		p.searchQuery = ""
		p.applyFilters()
		p.cursor = 0
		p.scrollOff = 0
		return p, nil
	case "enter":
		p.searchMode = false
		// Keep the filtered results visible
		return p, nil
	case "backspace":
		if len(p.searchQuery) > 0 {
			p.searchQuery = p.searchQuery[:len(p.searchQuery)-1]
			p.applyFilters()
			p.cursor = 0
			p.scrollOff = 0
		}
		return p, nil
	case "ctrl+n", "down":
		issues := p.getDisplayIssues()
		if p.cursor < len(issues)-1 {
			p.cursor++
			p.updateSelectedIssue()
		}
		return p, nil
	case "ctrl+p", "up":
		if p.cursor > 0 {
			p.cursor--
			p.updateSelectedIssue()
		}
		return p, nil
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			p.searchQuery += string(msg.Runes)
			p.applyFilters()
			p.cursor = 0
			p.scrollOff = 0
			p.updateSelectedIssue()
		}
		return p, nil
	}
}
