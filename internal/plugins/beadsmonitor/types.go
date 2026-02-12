package beadsmonitor

import "time"

// Status represents the status of a beads issue.
type Status string

const (
	StatusOpen       Status = "open"
	StatusInProgress Status = "in_progress"
	StatusBlocked    Status = "blocked"
	StatusDeferred   Status = "deferred"
	StatusClosed     Status = "closed"
)

// AllStatuses returns all status values in display order.
func AllStatuses() []Status {
	return []Status{StatusOpen, StatusInProgress, StatusBlocked, StatusDeferred, StatusClosed}
}

// Label returns a human-friendly label for the status.
func (s Status) Label() string {
	switch s {
	case StatusOpen:
		return "Open"
	case StatusInProgress:
		return "In Progress"
	case StatusBlocked:
		return "Blocked"
	case StatusDeferred:
		return "Deferred"
	case StatusClosed:
		return "Closed"
	default:
		return string(s)
	}
}

// Icon returns a single-char icon for the status.
func (s Status) Icon() string {
	switch s {
	case StatusOpen:
		return "\u25cb" // ○
	case StatusInProgress:
		return "\u25d4" // ◔
	case StatusBlocked:
		return "\u25a0" // ■
	case StatusDeferred:
		return "\u25cc" // ◌
	case StatusClosed:
		return "\u25cf" // ●
	default:
		return "?"
	}
}

// IssueType represents the type of a beads issue.
type IssueType string

const (
	TypeTask    IssueType = "task"
	TypeBug     IssueType = "bug"
	TypeFeature IssueType = "feature"
	TypeEpic    IssueType = "epic"
	TypeChore   IssueType = "chore"
)

// AllIssueTypes returns all issue type values.
func AllIssueTypes() []IssueType {
	return []IssueType{TypeTask, TypeBug, TypeFeature, TypeEpic, TypeChore}
}

// DependencyType represents the relationship between issues.
type DependencyType string

const (
	DepBlocks            DependencyType = "blocks"
	DepParentChild       DependencyType = "parent-child"
	DepRelated           DependencyType = "related"
	DepDiscoveredFrom    DependencyType = "discovered-from"
	DepConditionalBlocks DependencyType = "conditional-blocks"
)

// PriorityLabel returns a human-friendly label for a priority level.
func PriorityLabel(p int) string {
	switch p {
	case 0:
		return "Critical"
	case 1:
		return "High"
	case 2:
		return "Medium"
	case 3:
		return "Low"
	case 4:
		return "Backlog"
	default:
		return "Unknown"
	}
}

// PriorityShort returns a short label like P0, P1, etc.
func PriorityShort(p int) string {
	if p >= 0 && p <= 4 {
		return "P" + string(rune('0'+p))
	}
	return "P?"
}

// Issue represents a beads issue.
type Issue struct {
	ID                 string        `json:"id"`
	Title              string        `json:"title"`
	Description        string        `json:"description"`
	Design             string        `json:"design,omitempty"`
	AcceptanceCriteria string        `json:"acceptance_criteria,omitempty"`
	Notes              string        `json:"notes,omitempty"`
	Status             Status        `json:"status"`
	Priority           int           `json:"priority"`
	IssueType          IssueType     `json:"issue_type"`
	Assignee           string        `json:"assignee,omitempty"`
	Labels             []string      `json:"labels,omitempty"`
	Dependencies       []*Dependency `json:"dependencies,omitempty"`
	Comments           []*Comment    `json:"comments,omitempty"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
	ClosedAt           *time.Time    `json:"closed_at,omitempty"`
	EstimatedMinutes   *int          `json:"estimated_minutes,omitempty"`
	DueDate            *time.Time    `json:"due_date,omitempty"`
	ExternalRef        *string       `json:"external_ref,omitempty"`
}

// ShortID returns a truncated ID for display (first 8 chars).
func (i *Issue) ShortID() string {
	if len(i.ID) <= 8 {
		return i.ID
	}
	return i.ID[:8]
}

// Dependency represents a relationship between two issues.
type Dependency struct {
	IssueID     string         `json:"issue_id"`
	DependsOnID string         `json:"depends_on_id"`
	Type        DependencyType `json:"type"`
	CreatedAt   time.Time      `json:"created_at"`
	CreatedBy   string         `json:"created_by"`
}

// Comment represents a comment on an issue.
type Comment struct {
	ID        int64     `json:"id"`
	IssueID   string    `json:"issue_id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

// Filter holds criteria for filtering issues.
type Filter struct {
	Status   *Status
	Type     *IssueType
	Priority *int
	Label    *string
	Assignee *string
}

// IsEmpty returns true if no filter criteria are set.
func (f *Filter) IsEmpty() bool {
	return f.Status == nil && f.Type == nil && f.Priority == nil && f.Label == nil && f.Assignee == nil
}

// ScoredIssue holds an issue with a fuzzy search score.
type ScoredIssue struct {
	Issue Issue
	Score float64
}

// Board represents issues organized into kanban columns.
type Board struct {
	Columns []BoardColumn
}

// BoardColumn represents a single kanban column.
type BoardColumn struct {
	Status Status
	Issues []Issue
}

// Stats holds computed statistics about issues.
type Stats struct {
	Total           int
	ByStatus        map[Status]int
	ByType          map[IssueType]int
	ByPriority      map[int]int
	ByAssignee      map[string]int
	ByLabel         map[string]int
	RecentlyUpdated []Issue
}

// DepNode represents a node in a dependency tree.
type DepNode struct {
	Issue    Issue
	Children []*DepNode
	Depth    int
}

// FlatDepEntry is a flattened tree entry for rendering.
type FlatDepEntry struct {
	Issue     Issue
	Depth     int
	IsLast    bool   // last child at this level
	Prefix    string // tree drawing prefix
	Collapsed bool
}

// CreateOptions holds options for creating an issue.
type CreateOptions struct {
	Type        IssueType
	Priority    int
	Assignee    string
	Description string
	Labels      []string
}

// UpdateOptions holds options for updating an issue.
type UpdateOptions struct {
	Title    *string
	Status   *Status
	Priority *int
	Assignee *string
	Type     *IssueType
}
