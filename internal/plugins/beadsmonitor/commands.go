package beadsmonitor

import "github.com/marcus/sidecar/internal/plugin"

// Commands returns the available commands for footer hints.
func (p *Plugin) Commands() []plugin.Command {
	// Not installed / not initialized - minimal commands
	if !p.bdInstalled {
		return nil
	}
	if !p.bdInitialized {
		return []plugin.Command{
			{ID: "init", Name: "Init", Description: "Initialize beads", Category: plugin.CategoryActions, Context: "beads-init", Priority: 1},
		}
	}

	// Modal commands
	if p.activeModal != ModalNone {
		return p.modalCommands()
	}

	// Search mode
	if p.searchMode {
		return []plugin.Command{
			{ID: "search-select", Name: "Select", Description: "Select result", Category: plugin.CategorySearch, Context: "beads-search", Priority: 1},
			{ID: "search-cancel", Name: "Cancel", Description: "Exit search", Category: plugin.CategorySearch, Context: "beads-search", Priority: 2},
		}
	}

	// View-specific commands
	switch p.viewMode {
	case ViewModeKanban:
		return []plugin.Command{
			{ID: "open", Name: "Open", Description: "Open issue detail", Category: plugin.CategoryActions, Context: "beads-kanban", Priority: 1},
			{ID: "new", Name: "New", Description: "Create issue", Category: plugin.CategoryActions, Context: "beads-kanban", Priority: 2},
			{ID: "update", Name: "Update", Description: "Update issue", Category: plugin.CategoryActions, Context: "beads-kanban", Priority: 3},
			{ID: "list-view", Name: "List", Description: "Switch to list view", Category: plugin.CategoryView, Context: "beads-kanban", Priority: 4},
			{ID: "stats-view", Name: "Stats", Description: "Switch to stats view", Category: plugin.CategoryView, Context: "beads-kanban", Priority: 5},
			{ID: "deps-view", Name: "Deps", Description: "Switch to deps view", Category: plugin.CategoryView, Context: "beads-kanban", Priority: 6},
			{ID: "refresh", Name: "Refresh", Description: "Reload issues", Category: plugin.CategoryActions, Context: "beads-kanban", Priority: 7},
		}

	case ViewModeStats:
		return []plugin.Command{
			{ID: "list-view", Name: "List", Description: "Switch to list view", Category: plugin.CategoryView, Context: "beads-stats", Priority: 1},
			{ID: "kanban-view", Name: "Kanban", Description: "Switch to kanban view", Category: plugin.CategoryView, Context: "beads-stats", Priority: 2},
			{ID: "deps-view", Name: "Deps", Description: "Switch to deps view", Category: plugin.CategoryView, Context: "beads-stats", Priority: 3},
			{ID: "refresh", Name: "Refresh", Description: "Reload issues", Category: plugin.CategoryActions, Context: "beads-stats", Priority: 4},
		}

	case ViewModeDeps:
		return []plugin.Command{
			{ID: "open", Name: "Open", Description: "Open issue detail", Category: plugin.CategoryActions, Context: "beads-deps", Priority: 1},
			{ID: "search", Name: "Search", Description: "Search issues", Category: plugin.CategorySearch, Context: "beads-deps", Priority: 2},
			{ID: "list-view", Name: "List", Description: "Switch to list view", Category: plugin.CategoryView, Context: "beads-deps", Priority: 3},
			{ID: "kanban-view", Name: "Kanban", Description: "Switch to kanban view", Category: plugin.CategoryView, Context: "beads-deps", Priority: 4},
			{ID: "stats-view", Name: "Stats", Description: "Switch to stats view", Category: plugin.CategoryView, Context: "beads-deps", Priority: 5},
			{ID: "refresh", Name: "Refresh", Description: "Reload issues", Category: plugin.CategoryActions, Context: "beads-deps", Priority: 6},
		}

	default: // List mode
		cmds := []plugin.Command{
			{ID: "new", Name: "New", Description: "Create issue", Category: plugin.CategoryActions, Context: "beads-list", Priority: 1},
			{ID: "update", Name: "Update", Description: "Update issue", Category: plugin.CategoryActions, Context: "beads-list", Priority: 2},
			{ID: "close", Name: "Close", Description: "Close issue", Category: plugin.CategoryActions, Context: "beads-list", Priority: 3},
			{ID: "labels", Name: "Labels", Description: "Manage labels", Category: plugin.CategoryActions, Context: "beads-list", Priority: 4},
			{ID: "search", Name: "Search", Description: "Search issues", Category: plugin.CategorySearch, Context: "beads-list", Priority: 5},
			{ID: "filter", Name: "Filter", Description: "Filter issues", Category: plugin.CategorySearch, Context: "beads-list", Priority: 6},
		}
		if !p.activeFilter.IsEmpty() {
			cmds = append(cmds,
				plugin.Command{ID: "clear-filter", Name: "Unfilter", Description: "Clear filter", Category: plugin.CategorySearch, Context: "beads-list", Priority: 0},
			)
		}
		cmds = append(cmds,
			plugin.Command{ID: "kanban-view", Name: "Kanban", Description: "Switch to kanban view", Category: plugin.CategoryView, Context: "beads-list", Priority: 7},
			plugin.Command{ID: "stats-view", Name: "Stats", Description: "Switch to stats view", Category: plugin.CategoryView, Context: "beads-list", Priority: 8},
			plugin.Command{ID: "deps-view", Name: "Deps", Description: "Switch to deps view", Category: plugin.CategoryView, Context: "beads-list", Priority: 9},
			plugin.Command{ID: "refresh", Name: "Refresh", Description: "Reload issues", Category: plugin.CategoryActions, Context: "beads-list", Priority: 10},
		)
		return cmds
	}
}

// modalCommands returns commands for the current modal.
func (p *Plugin) modalCommands() []plugin.Command {
	switch p.activeModal {
	case ModalCreate:
		return []plugin.Command{
			{ID: "create-confirm", Name: "Create", Description: "Create issue", Category: plugin.CategoryActions, Context: "beads-create", Priority: 1},
			{ID: "cancel", Name: "Cancel", Description: "Cancel", Category: plugin.CategoryActions, Context: "beads-create", Priority: 2},
		}
	case ModalUpdate:
		return []plugin.Command{
			{ID: "update-confirm", Name: "Update", Description: "Update issue", Category: plugin.CategoryActions, Context: "beads-update", Priority: 1},
			{ID: "cancel", Name: "Cancel", Description: "Cancel", Category: plugin.CategoryActions, Context: "beads-update", Priority: 2},
		}
	case ModalClose:
		return []plugin.Command{
			{ID: "close-confirm", Name: "Close", Description: "Close issue", Category: plugin.CategoryActions, Context: "beads-close", Priority: 1},
			{ID: "cancel", Name: "Cancel", Description: "Cancel", Category: plugin.CategoryActions, Context: "beads-close", Priority: 2},
		}
	case ModalLabel:
		return []plugin.Command{
			{ID: "add-label", Name: "Add", Description: "Add label", Category: plugin.CategoryActions, Context: "beads-label", Priority: 1},
			{ID: "cancel", Name: "Done", Description: "Close label editor", Category: plugin.CategoryActions, Context: "beads-label", Priority: 2},
		}
	case ModalFilter:
		return []plugin.Command{
			{ID: "apply-filter", Name: "Apply", Description: "Apply filter", Category: plugin.CategoryActions, Context: "beads-filter", Priority: 1},
			{ID: "cancel", Name: "Cancel", Description: "Cancel", Category: plugin.CategoryActions, Context: "beads-filter", Priority: 2},
		}
	case ModalInit:
		return []plugin.Command{
			{ID: "init-confirm", Name: "Init", Description: "Initialize beads", Category: plugin.CategoryActions, Context: "beads-init", Priority: 1},
			{ID: "cancel", Name: "Cancel", Description: "Cancel", Category: plugin.CategoryActions, Context: "beads-init", Priority: 2},
		}
	}
	return nil
}

// FocusContext returns the current focus context.
func (p *Plugin) FocusContext() string {
	if !p.bdInstalled || !p.bdInitialized {
		return "beads-init"
	}
	if p.activeModal != ModalNone {
		switch p.activeModal {
		case ModalCreate:
			return "beads-create"
		case ModalUpdate:
			return "beads-update"
		case ModalClose:
			return "beads-close"
		case ModalLabel:
			return "beads-label"
		case ModalFilter:
			return "beads-filter"
		case ModalInit:
			return "beads-init"
		}
	}
	if p.searchMode {
		return "beads-search"
	}
	switch p.viewMode {
	case ViewModeKanban:
		return "beads-kanban"
	case ViewModeStats:
		return "beads-stats"
	case ViewModeDeps:
		return "beads-deps"
	default:
		if p.activePane == PaneDetail {
			return "beads-detail"
		}
		return "beads-list"
	}
}
