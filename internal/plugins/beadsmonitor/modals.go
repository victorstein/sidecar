package beadsmonitor

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/marcus/sidecar/internal/plugin"
	"github.com/marcus/sidecar/internal/styles"
)

// handleModalKey handles keyboard input for all modals.
func (p *Plugin) handleModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	key := msg.String()

	// Escape always closes modal
	if key == "esc" {
		p.activeModal = ModalNone
		return p, nil
	}

	switch p.activeModal {
	case ModalCreate:
		return p.handleCreateModalKey(msg)
	case ModalUpdate:
		return p.handleUpdateModalKey(msg)
	case ModalClose:
		return p.handleCloseModalKey(msg)
	case ModalLabel:
		return p.handleLabelModalKey(msg)
	case ModalFilter:
		return p.handleFilterModalKey(msg)
	case ModalInit:
		return p.handleUninitializedKey(msg)
	}
	return p, nil
}

// handleCreateModalKey handles create modal input.
func (p *Plugin) handleCreateModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	key := msg.String()

	switch key {
	case "tab", "down":
		p.createFieldIdx = (p.createFieldIdx + 1) % 5 // title, type, priority, assignee, desc
	case "shift+tab", "up":
		p.createFieldIdx = (p.createFieldIdx + 4) % 5
	case "enter":
		if p.createTitle != "" {
			p.activeModal = ModalNone
			return p, p.doCreate()
		}
	case "left":
		switch p.createFieldIdx {
		case 1: // type
			if p.createTypeIdx > 0 {
				p.createTypeIdx--
			}
		case 2: // priority
			if p.createPriorityIdx > 0 {
				p.createPriorityIdx--
			}
		}
	case "right":
		switch p.createFieldIdx {
		case 1: // type
			if p.createTypeIdx < len(AllIssueTypes())-1 {
				p.createTypeIdx++
			}
		case 2: // priority
			if p.createPriorityIdx < 4 {
				p.createPriorityIdx++
			}
		}
	case "backspace":
		switch p.createFieldIdx {
		case 0: // title
			if len(p.createTitle) > 0 {
				p.createTitle = p.createTitle[:len(p.createTitle)-1]
			}
		case 3: // assignee
			if len(p.createAssignee) > 0 {
				p.createAssignee = p.createAssignee[:len(p.createAssignee)-1]
			}
		case 4: // desc
			if len(p.createDescription) > 0 {
				p.createDescription = p.createDescription[:len(p.createDescription)-1]
			}
		}
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			ch := string(msg.Runes)
			switch p.createFieldIdx {
			case 0:
				p.createTitle += ch
			case 3:
				p.createAssignee += ch
			case 4:
				p.createDescription += ch
			}
		}
	}
	return p, nil
}

// handleUpdateModalKey handles update modal input.
func (p *Plugin) handleUpdateModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	key := msg.String()

	switch key {
	case "tab", "down":
		p.updateFieldIdx = (p.updateFieldIdx + 1) % 5 // title, status, priority, assignee, type
	case "shift+tab", "up":
		p.updateFieldIdx = (p.updateFieldIdx + 4) % 5
	case "enter":
		p.activeModal = ModalNone
		return p, p.doUpdate()
	case "left":
		switch p.updateFieldIdx {
		case 1: // status
			if p.updateStatusIdx > 0 {
				p.updateStatusIdx--
			}
		case 2: // priority
			if p.updatePriorityIdx > 0 {
				p.updatePriorityIdx--
			}
		case 4: // type
			if p.updateTypeIdx > 0 {
				p.updateTypeIdx--
			}
		}
	case "right":
		switch p.updateFieldIdx {
		case 1: // status
			if p.updateStatusIdx < len(AllStatuses())-1 {
				p.updateStatusIdx++
			}
		case 2: // priority
			if p.updatePriorityIdx < 4 {
				p.updatePriorityIdx++
			}
		case 4: // type
			if p.updateTypeIdx < len(AllIssueTypes())-1 {
				p.updateTypeIdx++
			}
		}
	case "backspace":
		switch p.updateFieldIdx {
		case 0: // title
			if len(p.updateTitle) > 0 {
				p.updateTitle = p.updateTitle[:len(p.updateTitle)-1]
			}
		case 3: // assignee
			if len(p.updateAssignee) > 0 {
				p.updateAssignee = p.updateAssignee[:len(p.updateAssignee)-1]
			}
		}
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			ch := string(msg.Runes)
			switch p.updateFieldIdx {
			case 0:
				p.updateTitle += ch
			case 3:
				p.updateAssignee += ch
			}
		}
	}
	return p, nil
}

// handleCloseModalKey handles close modal input.
func (p *Plugin) handleCloseModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "enter":
		p.activeModal = ModalNone
		return p, p.doClose()
	case "backspace":
		if len(p.closeReason) > 0 {
			p.closeReason = p.closeReason[:len(p.closeReason)-1]
		}
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			p.closeReason += string(msg.Runes)
		}
	}
	return p, nil
}

// handleLabelModalKey handles label modal input.
func (p *Plugin) handleLabelModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "enter":
		if p.labelInput != "" {
			cmd := p.doAddLabel()
			p.labelInput = ""
			return p, cmd
		}
		// Close modal when empty enter
		p.activeModal = ModalNone
	case "backspace":
		if len(p.labelInput) > 0 {
			p.labelInput = p.labelInput[:len(p.labelInput)-1]
		}
	case "ctrl+d":
		// Remove last label
		if len(p.labelExisting) > 0 {
			label := p.labelExisting[len(p.labelExisting)-1]
			p.labelExisting = p.labelExisting[:len(p.labelExisting)-1]
			return p, p.doRemoveLabel(label)
		}
	default:
		if len(msg.Runes) > 0 && msg.Runes[0] >= 32 {
			p.labelInput += string(msg.Runes)
		}
	}
	return p, nil
}

// handleFilterModalKey handles filter modal input.
func (p *Plugin) handleFilterModalKey(msg tea.KeyMsg) (plugin.Plugin, tea.Cmd) {
	switch msg.String() {
	case "tab", "down":
		p.filterFieldIdx = (p.filterFieldIdx + 1) % 3 // status, type, priority
	case "shift+tab", "up":
		p.filterFieldIdx = (p.filterFieldIdx + 2) % 3
	case "left":
		switch p.filterFieldIdx {
		case 0:
			if p.filterStatusIdx > 0 {
				p.filterStatusIdx--
			}
		case 1:
			if p.filterTypeIdx > 0 {
				p.filterTypeIdx--
			}
		case 2:
			if p.filterPriorityIdx > 0 {
				p.filterPriorityIdx--
			}
		}
	case "right":
		switch p.filterFieldIdx {
		case 0:
			if p.filterStatusIdx < len(AllStatuses()) { // +1 for "All"
				p.filterStatusIdx++
			}
		case 1:
			if p.filterTypeIdx < len(AllIssueTypes()) {
				p.filterTypeIdx++
			}
		case 2:
			if p.filterPriorityIdx < 5 { // 0-4 + "All"
				p.filterPriorityIdx++
			}
		}
	case "enter":
		// Apply filter
		p.activeFilter = Filter{}
		if p.filterStatusIdx > 0 {
			s := AllStatuses()[p.filterStatusIdx-1]
			p.activeFilter.Status = &s
		}
		if p.filterTypeIdx > 0 {
			t := AllIssueTypes()[p.filterTypeIdx-1]
			p.activeFilter.Type = &t
		}
		if p.filterPriorityIdx > 0 {
			pri := p.filterPriorityIdx - 1
			p.activeFilter.Priority = &pri
		}
		p.activeModal = ModalNone
		p.applyFilters()
		p.cursor = 0
		p.scrollOff = 0
	}
	return p, nil
}

// renderModal renders the active modal.
func (p *Plugin) renderModal() string {
	switch p.activeModal {
	case ModalCreate:
		return p.renderCreateModal()
	case ModalUpdate:
		return p.renderUpdateModal()
	case ModalClose:
		return p.renderCloseModal()
	case ModalLabel:
		return p.renderLabelModal()
	case ModalFilter:
		return p.renderFilterModal()
	}
	return ""
}

// renderCreateModal renders the create issue modal.
func (p *Plugin) renderCreateModal() string {
	var sb strings.Builder
	sb.WriteString(styles.Title.Render("Create Issue"))
	sb.WriteString("\n\n")

	fields := []string{"Title", "Type", "Priority", "Assignee", "Description"}
	for i, label := range fields {
		active := i == p.createFieldIdx
		prefix := "  "
		if active {
			prefix = "> "
		}

		switch i {
		case 0: // Title
			val := p.createTitle
			if active {
				val += "_"
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, label, val))
		case 1: // Type
			types := AllIssueTypes()
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			for ti, t := range types {
				if ti == p.createTypeIdx {
					sb.WriteString(styles.Code.Render("[" + string(t) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + string(t) + " "))
				}
			}
			sb.WriteString("\n")
		case 2: // Priority
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			for pi := 0; pi <= 4; pi++ {
				if pi == p.createPriorityIdx {
					sb.WriteString(styles.Code.Render("[" + PriorityShort(pi) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + PriorityShort(pi) + " "))
				}
			}
			sb.WriteString("\n")
		case 3: // Assignee
			val := p.createAssignee
			if active {
				val += "_"
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, label, val))
		case 4: // Description
			val := p.createDescription
			if active {
				val += "_"
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, label, val))
		}
	}

	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("Enter to create, Esc to cancel"))
	return sb.String()
}

// renderUpdateModal renders the update issue modal.
func (p *Plugin) renderUpdateModal() string {
	var sb strings.Builder
	sb.WriteString(styles.Title.Render("Update Issue"))
	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("ID: " + p.updateID))
	sb.WriteString("\n\n")

	fields := []string{"Title", "Status", "Priority", "Assignee", "Type"}
	for i, label := range fields {
		active := i == p.updateFieldIdx
		prefix := "  "
		if active {
			prefix = "> "
		}

		switch i {
		case 0: // Title
			val := p.updateTitle
			if active {
				val += "_"
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, label, val))
		case 1: // Status
			statuses := AllStatuses()
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			for si, s := range statuses {
				if si == p.updateStatusIdx {
					sb.WriteString(styles.Code.Render("[" + s.Label() + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + s.Label() + " "))
				}
			}
			sb.WriteString("\n")
		case 2: // Priority
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			for pi := 0; pi <= 4; pi++ {
				if pi == p.updatePriorityIdx {
					sb.WriteString(styles.Code.Render("[" + PriorityShort(pi) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + PriorityShort(pi) + " "))
				}
			}
			sb.WriteString("\n")
		case 3: // Assignee
			val := p.updateAssignee
			if active {
				val += "_"
			}
			sb.WriteString(fmt.Sprintf("%s%s: %s\n", prefix, label, val))
		case 4: // Type
			types := AllIssueTypes()
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			for ti, t := range types {
				if ti == p.updateTypeIdx {
					sb.WriteString(styles.Code.Render("[" + string(t) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + string(t) + " "))
				}
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("Enter to update, Esc to cancel"))
	return sb.String()
}

// renderCloseModal renders the close issue modal.
func (p *Plugin) renderCloseModal() string {
	var sb strings.Builder
	sb.WriteString(styles.Title.Render("Close Issue"))
	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("ID: " + p.closeID))
	sb.WriteString("\n\n")

	sb.WriteString("Reason: ")
	sb.WriteString(p.closeReason)
	sb.WriteString("_")
	sb.WriteString("\n\n")
	sb.WriteString(styles.Muted.Render("Enter to close, Esc to cancel"))
	return sb.String()
}

// renderLabelModal renders the label management modal.
func (p *Plugin) renderLabelModal() string {
	var sb strings.Builder
	sb.WriteString(styles.Title.Render("Labels"))
	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("ID: " + p.labelID))
	sb.WriteString("\n\n")

	// Existing labels
	if len(p.labelExisting) > 0 {
		sb.WriteString(styles.Muted.Render("Current: "))
		for i, l := range p.labelExisting {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(styles.Code.Render(l))
		}
		sb.WriteString("\n")
		sb.WriteString(styles.Muted.Render("(Ctrl+D to remove last)"))
		sb.WriteString("\n")
	} else {
		sb.WriteString(styles.Muted.Render("No labels"))
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	sb.WriteString("Add label: ")
	sb.WriteString(p.labelInput)
	sb.WriteString("_")
	sb.WriteString("\n\n")
	sb.WriteString(styles.Muted.Render("Enter to add, Esc to close"))
	return sb.String()
}

// renderFilterModal renders the filter modal.
func (p *Plugin) renderFilterModal() string {
	var sb strings.Builder
	sb.WriteString(styles.Title.Render("Filter Issues"))
	sb.WriteString("\n\n")

	fields := []string{"Status", "Type", "Priority"}
	for i, label := range fields {
		active := i == p.filterFieldIdx
		prefix := "  "
		if active {
			prefix = "> "
		}

		switch i {
		case 0: // Status
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			// "All" option
			if p.filterStatusIdx == 0 {
				sb.WriteString(styles.Code.Render("[All]"))
			} else {
				sb.WriteString(styles.Muted.Render(" All "))
			}
			for si, s := range AllStatuses() {
				if si+1 == p.filterStatusIdx {
					sb.WriteString(styles.Code.Render("[" + s.Label() + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + s.Label() + " "))
				}
			}
			sb.WriteString("\n")
		case 1: // Type
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			if p.filterTypeIdx == 0 {
				sb.WriteString(styles.Code.Render("[All]"))
			} else {
				sb.WriteString(styles.Muted.Render(" All "))
			}
			for ti, t := range AllIssueTypes() {
				if ti+1 == p.filterTypeIdx {
					sb.WriteString(styles.Code.Render("[" + string(t) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + string(t) + " "))
				}
			}
			sb.WriteString("\n")
		case 2: // Priority
			sb.WriteString(fmt.Sprintf("%s%s: ", prefix, label))
			if p.filterPriorityIdx == 0 {
				sb.WriteString(styles.Code.Render("[All]"))
			} else {
				sb.WriteString(styles.Muted.Render(" All "))
			}
			for pi := 0; pi <= 4; pi++ {
				if pi+1 == p.filterPriorityIdx {
					sb.WriteString(styles.Code.Render("[" + PriorityShort(pi) + "]"))
				} else {
					sb.WriteString(styles.Muted.Render(" " + PriorityShort(pi) + " "))
				}
			}
			sb.WriteString("\n")
		}
	}

	sb.WriteString("\n")
	sb.WriteString(styles.Muted.Render("Enter to apply, Esc to cancel"))
	return sb.String()
}
