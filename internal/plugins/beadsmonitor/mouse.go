package beadsmonitor

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/marcus/sidecar/internal/mouse"
	"github.com/marcus/sidecar/internal/plugin"
)

// handleMouse processes mouse events.
func (p *Plugin) handleMouse(msg tea.MouseMsg) (plugin.Plugin, tea.Cmd) {
	if p.mouseHandler == nil {
		return p, nil
	}

	action := p.mouseHandler.HandleMouse(msg)

	switch action.Type {
	case mouse.ActionClick:
		return p.handleMouseClick(action)

	case mouse.ActionScrollUp:
		return p.handleMouseScroll(-3)

	case mouse.ActionScrollDown:
		return p.handleMouseScroll(3)
	}

	return p, nil
}

// handleMouseClick handles a mouse click action.
func (p *Plugin) handleMouseClick(action mouse.MouseAction) (plugin.Plugin, tea.Cmd) {
	if action.Region == nil {
		return p, nil
	}

	id := action.Region.ID

	// Issue list clicks
	if strings.HasPrefix(id, "issue-") {
		if idx, ok := action.Region.Data.(int); ok {
			issues := p.getDisplayIssues()
			if idx >= 0 && idx < len(issues) {
				p.cursor = idx
				p.updateSelectedIssue()
			}
		}
		return p, nil
	}

	// Kanban card clicks
	if strings.HasPrefix(id, "kanban-") {
		// Parse "kanban-{col}-{row}"
		var col, row int
		if _, err := fmt.Sscanf(id, "kanban-%d-%d", &col, &row); err == nil {
			if p.board != nil && col < len(p.board.Columns) && row < len(p.board.Columns[col].Issues) {
				p.kanbanCol = col
				p.kanbanRow = row
			}
		}
		return p, nil
	}

	// Dep tree clicks
	if strings.HasPrefix(id, "dep-") {
		if idx, ok := action.Region.Data.(int); ok {
			if idx >= 0 && idx < len(p.flatDeps) {
				p.depsCursor = idx
			}
		}
		return p, nil
	}

	return p, nil
}

// handleMouseScroll handles scroll events.
func (p *Plugin) handleMouseScroll(delta int) (plugin.Plugin, tea.Cmd) {
	switch p.viewMode {
	case ViewModeList:
		issues := p.getDisplayIssues()
		p.cursor += delta
		if p.cursor < 0 {
			p.cursor = 0
		}
		if p.cursor >= len(issues) {
			p.cursor = len(issues) - 1
		}
		if p.cursor < 0 {
			p.cursor = 0
		}
		p.updateSelectedIssue()

	case ViewModeDeps:
		p.depsCursor += delta
		if p.depsCursor < 0 {
			p.depsCursor = 0
		}
		if p.depsCursor >= len(p.flatDeps) {
			p.depsCursor = len(p.flatDeps) - 1
		}
		if p.depsCursor < 0 {
			p.depsCursor = 0
		}

	case ViewModeKanban:
		if p.board != nil && p.kanbanCol < len(p.board.Columns) {
			col := p.board.Columns[p.kanbanCol]
			p.kanbanRow += delta
			if p.kanbanRow < 0 {
				p.kanbanRow = 0
			}
			if p.kanbanRow >= len(col.Issues) {
				p.kanbanRow = len(col.Issues) - 1
			}
			if p.kanbanRow < 0 {
				p.kanbanRow = 0
			}
		}
	}

	return p, nil
}
