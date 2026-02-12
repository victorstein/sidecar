package beadsmonitor

import (
	"sort"
	"strings"
)

// FilterIssues applies the given filter to the issues list in memory.
func FilterIssues(issues []Issue, f Filter) []Issue {
	if f.IsEmpty() {
		return issues
	}

	result := make([]Issue, 0, len(issues))
	for _, issue := range issues {
		if f.Status != nil && issue.Status != *f.Status {
			continue
		}
		if f.Type != nil && issue.IssueType != *f.Type {
			continue
		}
		if f.Priority != nil && issue.Priority != *f.Priority {
			continue
		}
		if f.Assignee != nil && !strings.EqualFold(issue.Assignee, *f.Assignee) {
			continue
		}
		if f.Label != nil {
			found := false
			for _, l := range issue.Labels {
				if strings.EqualFold(l, *f.Label) {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		result = append(result, issue)
	}
	return result
}

// FuzzySearch scores issues against a query and returns matches sorted by score.
func FuzzySearch(issues []Issue, query string) []ScoredIssue {
	if query == "" {
		result := make([]ScoredIssue, len(issues))
		for i, issue := range issues {
			result[i] = ScoredIssue{Issue: issue, Score: 0}
		}
		return result
	}

	q := strings.ToLower(query)
	var results []ScoredIssue

	for _, issue := range issues {
		var score float64

		// Title match (3x weight)
		if strings.Contains(strings.ToLower(issue.Title), q) {
			score += 3.0
			// Bonus for prefix match
			if strings.HasPrefix(strings.ToLower(issue.Title), q) {
				score += 1.0
			}
		}

		// ID match (2x weight)
		if strings.Contains(strings.ToLower(issue.ID), q) {
			score += 2.0
		}

		// Label match (1x weight)
		for _, label := range issue.Labels {
			if strings.Contains(strings.ToLower(label), q) {
				score += 1.0
				break
			}
		}

		// Description match (0.5x weight)
		if strings.Contains(strings.ToLower(issue.Description), q) {
			score += 0.5
		}

		if score > 0 {
			results = append(results, ScoredIssue{Issue: issue, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}
