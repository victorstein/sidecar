package beadsmonitor

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/marcus/sidecar/internal/styles"
	"github.com/marcus/sidecar/internal/ui"
)

// renderListView renders the two-pane list view.
func (p *Plugin) renderListView() string {
	p.calculatePaneWidths()
	paneHeight := p.height
	if paneHeight < 4 {
		paneHeight = 4
	}
	innerHeight := paneHeight - 2
	if innerHeight < 1 {
		innerHeight = 1
	}

	detailWidth := p.width - p.listWidth - dividerWidth

	listContent := p.renderIssueList(innerHeight)
	detailContent := p.renderIssueDetail(innerHeight, detailWidth-4) // -4 for borders + padding

	left := styles.RenderPanel(listContent, p.listWidth, paneHeight, p.activePane == PaneList)
	right := styles.RenderPanel(detailContent, detailWidth, paneHeight, p.activePane == PaneDetail)
	div := ui.RenderDivider(paneHeight)

	// Register divider hit region for drag-to-resize
	p.mouseHandler.HitMap.AddRect(regionDivider, p.listWidth, 0, dividerWidth, paneHeight, nil)

	return lipgloss.JoinHorizontal(lipgloss.Top, left, div, right)
}

// renderIssueList renders the issue list pane content.
func (p *Plugin) renderIssueList(height int) string {
	var sb strings.Builder

	issues := p.getDisplayIssues()

	// Header line: count + optional filter/search indicator
	header := fmt.Sprintf("%d issues", len(issues))
	if p.searchMode {
		header = fmt.Sprintf("/%s (%d)", p.searchQuery, len(issues))
	} else if !p.activeFilter.IsEmpty() {
		header = fmt.Sprintf("[filtered] %d issues", len(issues))
	}
	sb.WriteString(styles.Muted.Render(header))
	sb.WriteString("\n")
	listHeight := height - 1 // account for header
	if listHeight < 1 {
		listHeight = 1
	}

	if len(issues) == 0 {
		sb.WriteString(styles.Muted.Render("No issues found"))
		return sb.String()
	}

	// Ensure cursor is visible
	p.ensureCursorVisible(listHeight, len(issues))

	// Register mouse regions
	p.mouseHandler.HitMap.Clear()

	// Render visible issues
	maxWidth := p.listWidth - 4 // borders + padding
	if maxWidth < 10 {
		maxWidth = 10
	}
	end := p.scrollOff + listHeight
	if end > len(issues) {
		end = len(issues)
	}
	linesRendered := 0
	for i := p.scrollOff; i < end && linesRendered < listHeight; i++ {
		issue := issues[i]
		selected := i == p.cursor

		// Register mouse region for this item
		p.mouseHandler.HitMap.AddRect(
			fmt.Sprintf("issue-%d", i),
			0, linesRendered+1, // +1 for header
			p.listWidth,
			1,
			i,
		)

		sb.WriteString(p.renderIssueRow(issue, selected, maxWidth))
		if linesRendered < listHeight-1 {
			sb.WriteString("\n")
		}
		linesRendered++
	}

	// Fill remaining lines
	for linesRendered < listHeight {
		sb.WriteString("\n")
		linesRendered++
	}

	return sb.String()
}

// renderIssueRow renders a single issue list row.
func (p *Plugin) renderIssueRow(issue Issue, selected bool, maxWidth int) string {
	var row strings.Builder

	// Status icon
	icon := issue.Status.Icon()

	// Priority indicator
	prio := PriorityShort(issue.Priority)

	// ID (dimmed, truncated)
	shortID := issue.ShortID()

	// Build prefix
	prefix := icon + " " + prio + " "
	prefixWidth := lipgloss.Width(prefix) + lipgloss.Width(shortID) + 1 // +1 for space

	// Title (truncated)
	titleWidth := maxWidth - prefixWidth
	if titleWidth < 5 {
		titleWidth = 5
	}
	title := issue.Title
	titleRunes := []rune(title)
	if len(titleRunes) > titleWidth {
		title = string(titleRunes[:titleWidth-3]) + "..."
	}

	if selected {
		// Full-width highlight for selected row
		plain := icon + " " + prio + " " + shortID + " " + title
		if len(plain) < maxWidth {
			plain += strings.Repeat(" ", maxWidth-len(plain))
		}
		return styles.ListItemSelected.Render(plain)
	}

	// Status icon colored by status
	row.WriteString(p.statusStyle(issue.Status).Render(icon))
	row.WriteString(" ")
	row.WriteString(p.priorityStyle(issue.Priority).Render(prio))
	row.WriteString(" ")
	row.WriteString(styles.Muted.Render(shortID))
	row.WriteString(" ")
	row.WriteString(styles.Body.Render(title))

	// Labels as colored pills (if space permits)
	if len(issue.Labels) > 0 {
		remaining := maxWidth - lipgloss.Width(row.String())
		if remaining > 4 {
			for _, label := range issue.Labels {
				pill := " " + label + " "
				if lipgloss.Width(pill)+1 > remaining {
					break
				}
				row.WriteString(" ")
				row.WriteString(styles.Code.Render(pill))
				remaining -= lipgloss.Width(pill) + 1
			}
		}
	}

	return row.String()
}

// renderIssueDetail renders the detail pane for the selected issue.
func (p *Plugin) renderIssueDetail(height, maxWidth int) string {
	if p.selectedIssue == nil {
		return styles.Muted.Render("No issue selected\n\nSelect an issue from the list")
	}

	var sb strings.Builder
	issue := p.selectedIssue

	// Title
	sb.WriteString(styles.Title.Render(issue.Title))
	sb.WriteString("\n\n")

	// Status + Priority + Type
	sb.WriteString(p.statusStyle(issue.Status).Render(issue.Status.Label()))
	sb.WriteString("  ")
	sb.WriteString(p.priorityStyle(issue.Priority).Render(PriorityLabel(issue.Priority)))
	sb.WriteString("  ")
	sb.WriteString(styles.Muted.Render(string(issue.IssueType)))
	sb.WriteString("\n")

	// ID
	sb.WriteString(styles.Muted.Render("ID: "+issue.ID))
	sb.WriteString("\n")

	// Assignee
	if issue.Assignee != "" {
		sb.WriteString(styles.Muted.Render("Assignee: "))
		sb.WriteString(styles.Body.Render(issue.Assignee))
		sb.WriteString("\n")
	}

	// Labels
	if len(issue.Labels) > 0 {
		sb.WriteString(styles.Muted.Render("Labels: "))
		for i, label := range issue.Labels {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(styles.Code.Render(label))
		}
		sb.WriteString("\n")
	}

	// Timestamps
	sb.WriteString(styles.Muted.Render("Created: " + formatShortTime(issue.CreatedAt)))
	sb.WriteString("  ")
	sb.WriteString(styles.Muted.Render("Updated: " + formatShortTime(issue.UpdatedAt)))
	sb.WriteString("\n")

	// Description
	if issue.Description != "" {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("Description:"))
		sb.WriteString("\n")
		// Wrap description text to available width
		desc := wordWrap(issue.Description, maxWidth)
		sb.WriteString(styles.Body.Render(desc))
		sb.WriteString("\n")
	}

	// Design
	if issue.Design != "" {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("Design:"))
		sb.WriteString("\n")
		sb.WriteString(styles.Body.Render(wordWrap(issue.Design, maxWidth)))
		sb.WriteString("\n")
	}

	// Acceptance Criteria
	if issue.AcceptanceCriteria != "" {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("Acceptance Criteria:"))
		sb.WriteString("\n")
		sb.WriteString(styles.Body.Render(wordWrap(issue.AcceptanceCriteria, maxWidth)))
		sb.WriteString("\n")
	}

	// Dependencies
	if len(issue.Dependencies) > 0 {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("Dependencies:"))
		sb.WriteString("\n")
		for _, dep := range issue.Dependencies {
			sb.WriteString("  ")
			sb.WriteString(styles.Body.Render(string(dep.Type)))
			sb.WriteString(" ")
			sb.WriteString(styles.Code.Render(dep.DependsOnID))
			sb.WriteString("\n")
		}
	}

	// Comments
	if len(issue.Comments) > 0 {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render(fmt.Sprintf("Comments (%d):", len(issue.Comments))))
		sb.WriteString("\n")
		for _, c := range issue.Comments {
			sb.WriteString("  ")
			sb.WriteString(styles.Code.Render(c.Author))
			sb.WriteString(" ")
			sb.WriteString(styles.Muted.Render(formatShortTime(c.CreatedAt)))
			sb.WriteString("\n  ")
			sb.WriteString(styles.Body.Render(wordWrap(c.Text, maxWidth-2)))
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// renderKanbanView renders the kanban board view.
func (p *Plugin) renderKanbanView() string {
	if p.board == nil {
		p.board = BuildBoard(p.filteredIssues)
	}

	height := p.height
	if height < 4 {
		height = 4
	}

	// Calculate column width
	numCols := len(p.board.Columns)
	if numCols == 0 {
		return styles.Muted.Render("No issues to display")
	}
	colWidth := (p.width - (numCols - 1)) / numCols // -1 for dividers
	if colWidth < 15 {
		colWidth = 15
	}

	// Render each column
	columns := make([]string, numCols)
	for ci, col := range p.board.Columns {
		var sb strings.Builder

		// Column header
		headerText := fmt.Sprintf("%s %s (%d)", col.Status.Icon(), col.Status.Label(), len(col.Issues))
		sb.WriteString(styles.Title.Render(headerText))
		sb.WriteString("\n")

		// Render issue cards
		innerHeight := height - 3 // header + borders
		for ri, issue := range col.Issues {
			if ri >= innerHeight {
				remaining := len(col.Issues) - ri
				sb.WriteString(styles.Muted.Render(fmt.Sprintf("  +%d more", remaining)))
				break
			}

			selected := ci == p.kanbanCol && ri == p.kanbanRow
			card := p.renderKanbanCard(issue, colWidth-4, selected)
			sb.WriteString(card)
			sb.WriteString("\n")
		}

		active := ci == p.kanbanCol
		columns[ci] = styles.RenderPanel(sb.String(), colWidth, height, active)
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, columns...)
}

// renderKanbanCard renders a single kanban card.
func (p *Plugin) renderKanbanCard(issue Issue, maxWidth int, selected bool) string {
	prio := PriorityShort(issue.Priority)
	title := issue.Title
	titleRunes := []rune(title)
	maxTitle := maxWidth - len(prio) - 2
	if maxTitle < 5 {
		maxTitle = 5
	}
	if len(titleRunes) > maxTitle {
		title = string(titleRunes[:maxTitle-3]) + "..."
	}

	line := prio + " " + title
	if selected {
		if len(line) < maxWidth {
			line += strings.Repeat(" ", maxWidth-len(line))
		}
		return styles.ListItemSelected.Render(line)
	}
	return p.priorityStyle(issue.Priority).Render(prio) + " " + styles.Body.Render(title)
}

// renderStatsView renders the stats dashboard.
func (p *Plugin) renderStatsView() string {
	if p.stats == nil {
		p.stats = ComputeStats(p.filteredIssues)
	}

	var sb strings.Builder
	s := p.stats

	sb.WriteString(styles.Title.Render(fmt.Sprintf("Stats (%d issues)", s.Total)))
	sb.WriteString("\n\n")

	// Status distribution
	sb.WriteString(styles.Muted.Render("By Status:"))
	sb.WriteString("\n")
	for _, status := range AllStatuses() {
		count := s.ByStatus[status]
		bar := renderBar(count, s.Total, 30)
		sb.WriteString(fmt.Sprintf("  %-12s %s %d\n", status.Label(), bar, count))
	}

	sb.WriteString("\n")

	// Type distribution
	sb.WriteString(styles.Muted.Render("By Type:"))
	sb.WriteString("\n")
	for _, t := range AllIssueTypes() {
		count := s.ByType[t]
		bar := renderBar(count, s.Total, 30)
		sb.WriteString(fmt.Sprintf("  %-12s %s %d\n", string(t), bar, count))
	}

	sb.WriteString("\n")

	// Priority distribution
	sb.WriteString(styles.Muted.Render("By Priority:"))
	sb.WriteString("\n")
	for i := 0; i <= 4; i++ {
		count := s.ByPriority[i]
		bar := renderBar(count, s.Total, 30)
		sb.WriteString(fmt.Sprintf("  %-12s %s %d\n", PriorityLabel(i), bar, count))
	}

	// Recently updated
	if len(s.RecentlyUpdated) > 0 {
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("Recently Updated:"))
		sb.WriteString("\n")
		for _, issue := range s.RecentlyUpdated {
			sb.WriteString(fmt.Sprintf("  %s %s %s\n",
				styles.Muted.Render(formatShortTime(issue.UpdatedAt)),
				issue.Status.Icon(),
				styles.Body.Render(issue.Title),
			))
		}
	}

	return sb.String()
}

// renderDepsView renders the dependency tree view.
func (p *Plugin) renderDepsView() string {
	if p.depRoots == nil {
		p.depRoots = BuildDepTree(p.filteredIssues)
		p.flatDeps = FlattenTree(p.depRoots)
	}

	var sb strings.Builder
	sb.WriteString(styles.Title.Render(fmt.Sprintf("Dependencies (%d entries)", len(p.flatDeps))))
	sb.WriteString("\n\n")

	if len(p.flatDeps) == 0 {
		sb.WriteString(styles.Muted.Render("No dependencies found"))
		return sb.String()
	}

	height := p.height - 3 // title + spacing
	if height < 1 {
		height = 1
	}

	p.ensureDepsCursorVisible(height)

	end := p.depsScrollOff + height
	if end > len(p.flatDeps) {
		end = len(p.flatDeps)
	}

	for i := p.depsScrollOff; i < end; i++ {
		entry := p.flatDeps[i]
		selected := i == p.depsCursor

		line := entry.Prefix + entry.Issue.Status.Icon() + " " + PriorityShort(entry.Issue.Priority) + " " + entry.Issue.Title

		if selected {
			maxW := p.width - 2
			if len(line) < maxW {
				line += strings.Repeat(" ", maxW-len(line))
			}
			sb.WriteString(styles.ListItemSelected.Render(line))
		} else {
			sb.WriteString(styles.Muted.Render(entry.Prefix))
			sb.WriteString(p.statusStyle(entry.Issue.Status).Render(entry.Issue.Status.Icon()))
			sb.WriteString(" ")
			sb.WriteString(p.priorityStyle(entry.Issue.Priority).Render(PriorityShort(entry.Issue.Priority)))
			sb.WriteString(" ")
			sb.WriteString(styles.Body.Render(entry.Issue.Title))
		}

		if i < end-1 {
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// statusStyle returns a lipgloss style for a status.
func (p *Plugin) statusStyle(s Status) lipgloss.Style {
	switch s {
	case StatusOpen:
		return styles.StatusStaged
	case StatusInProgress:
		return styles.StatusModified
	case StatusBlocked:
		return styles.StatusDeleted
	case StatusDeferred:
		return styles.Muted
	case StatusClosed:
		return styles.StatusStaged
	default:
		return styles.Body
	}
}

// priorityStyle returns a lipgloss style for a priority level.
func (p *Plugin) priorityStyle(priority int) lipgloss.Style {
	switch priority {
	case 0: // Critical
		return styles.StatusDeleted
	case 1: // High
		return styles.StatusModified
	case 2: // Medium
		return styles.Body
	case 3: // Low
		return styles.Muted
	case 4: // Backlog
		return styles.Subtle
	default:
		return styles.Body
	}
}

// renderBar renders a simple ASCII bar chart.
func renderBar(value, total, maxWidth int) string {
	if total == 0 || value == 0 {
		return strings.Repeat("\u2591", 0) // empty
	}
	width := value * maxWidth / total
	if width == 0 && value > 0 {
		width = 1
	}
	return strings.Repeat("\u2588", width) + strings.Repeat("\u2591", maxWidth-width)
}

// wordWrap wraps text at word boundaries to fit within maxWidth.
func wordWrap(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return text
	}
	var result strings.Builder
	for _, paragraph := range strings.Split(text, "\n") {
		if result.Len() > 0 {
			result.WriteString("\n")
		}
		words := strings.Fields(paragraph)
		lineLen := 0
		for i, word := range words {
			wordLen := len(word)
			if i > 0 && lineLen+1+wordLen > maxWidth {
				result.WriteString("\n")
				lineLen = 0
			} else if i > 0 {
				result.WriteString(" ")
				lineLen++
			}
			result.WriteString(word)
			lineLen += wordLen
		}
	}
	return result.String()
}
