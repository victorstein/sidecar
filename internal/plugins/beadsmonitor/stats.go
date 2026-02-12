package beadsmonitor

import "sort"

// ComputeStats computes statistics from a list of issues.
func ComputeStats(issues []Issue) *Stats {
	s := &Stats{
		Total:      len(issues),
		ByStatus:   make(map[Status]int),
		ByType:     make(map[IssueType]int),
		ByPriority: make(map[int]int),
		ByAssignee: make(map[string]int),
		ByLabel:    make(map[string]int),
	}

	for _, issue := range issues {
		s.ByStatus[issue.Status]++
		s.ByType[issue.IssueType]++
		s.ByPriority[issue.Priority]++
		if issue.Assignee != "" {
			s.ByAssignee[issue.Assignee]++
		}
		for _, label := range issue.Labels {
			s.ByLabel[label]++
		}
	}

	// Recently updated (top 5)
	sorted := make([]Issue, len(issues))
	copy(sorted, issues)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[j].UpdatedAt.Before(sorted[i].UpdatedAt)
	})
	if len(sorted) > 5 {
		sorted = sorted[:5]
	}
	s.RecentlyUpdated = sorted

	return s
}
