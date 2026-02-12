package beadsmonitor

import "sort"

// BuildBoard organizes issues into kanban columns by status.
func BuildBoard(issues []Issue) *Board {
	cols := make(map[Status][]Issue)
	for _, issue := range issues {
		cols[issue.Status] = append(cols[issue.Status], issue)
	}

	// Sort within each column: by priority (ascending), then by updated_at (descending)
	for s := range cols {
		sort.Slice(cols[s], func(i, j int) bool {
			if cols[s][i].Priority != cols[s][j].Priority {
				return cols[s][i].Priority < cols[s][j].Priority
			}
			return cols[s][j].UpdatedAt.Before(cols[s][i].UpdatedAt)
		})
	}

	// Build ordered columns
	statuses := AllStatuses()
	columns := make([]BoardColumn, 0, len(statuses))
	for _, s := range statuses {
		columns = append(columns, BoardColumn{
			Status: s,
			Issues: cols[s],
		})
	}

	return &Board{Columns: columns}
}
