package beadsmonitor

// IssuesLoadedMsg is sent when issues are loaded from bd.
type IssuesLoadedMsg struct {
	Issues []Issue
	Err    error
	Epoch  uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m IssuesLoadedMsg) GetEpoch() uint64 { return m.Epoch }

// IssueDetailLoadedMsg is sent when a single issue detail is loaded.
type IssueDetailLoadedMsg struct {
	Issue *Issue
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m IssueDetailLoadedMsg) GetEpoch() uint64 { return m.Epoch }

// IssueCreatedMsg is sent after creating an issue.
type IssueCreatedMsg struct {
	Issue *Issue
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m IssueCreatedMsg) GetEpoch() uint64 { return m.Epoch }

// IssueUpdatedMsg is sent after updating an issue.
type IssueUpdatedMsg struct {
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m IssueUpdatedMsg) GetEpoch() uint64 { return m.Epoch }

// IssueClosedMsg is sent after closing an issue.
type IssueClosedMsg struct {
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m IssueClosedMsg) GetEpoch() uint64 { return m.Epoch }

// LabelChangedMsg is sent after adding or removing a label.
type LabelChangedMsg struct {
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m LabelChangedMsg) GetEpoch() uint64 { return m.Epoch }

// InitCompleteMsg is sent after bd init completes.
type InitCompleteMsg struct {
	Err   error
	Epoch uint64
}

// GetEpoch returns the epoch for staleness detection.
func (m InitCompleteMsg) GetEpoch() uint64 { return m.Epoch }

// WatchEventMsg is sent when the file watcher detects changes in .beads/.
type WatchEventMsg struct{}
