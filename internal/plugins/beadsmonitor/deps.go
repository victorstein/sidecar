package beadsmonitor

// BuildDepTree constructs a dependency forest from issues.
// Root nodes are issues that are not blocked by any other issue.
func BuildDepTree(issues []Issue) []*DepNode {
	// Build lookup map
	issueMap := make(map[string]*Issue, len(issues))
	for i := range issues {
		issueMap[issues[i].ID] = &issues[i]
	}

	// Track which issues are children (blocked by others)
	hasParent := make(map[string]bool)

	// Build adjacency: parent -> children (parent blocks children)
	children := make(map[string][]string)
	for _, issue := range issues {
		for _, dep := range issue.Dependencies {
			if dep.Type == DepBlocks || dep.Type == DepConditionalBlocks || dep.Type == DepParentChild {
				// dep.DependsOnID blocks dep.IssueID
				children[dep.DependsOnID] = append(children[dep.DependsOnID], dep.IssueID)
				hasParent[dep.IssueID] = true
			}
		}
	}

	// Find root nodes (not blocked by anything)
	var roots []*DepNode
	visited := make(map[string]bool)

	for _, issue := range issues {
		if !hasParent[issue.ID] {
			node := buildNode(issue, children, issueMap, visited, 0)
			if node != nil {
				roots = append(roots, node)
			}
		}
	}

	return roots
}

func buildNode(issue Issue, children map[string][]string, issueMap map[string]*Issue, visited map[string]bool, depth int) *DepNode {
	if visited[issue.ID] {
		return &DepNode{Issue: issue, Depth: depth} // cycle detected, return leaf
	}
	visited[issue.ID] = true

	node := &DepNode{
		Issue: issue,
		Depth: depth,
	}

	for _, childID := range children[issue.ID] {
		if child, ok := issueMap[childID]; ok {
			childNode := buildNode(*child, children, issueMap, visited, depth+1)
			if childNode != nil {
				node.Children = append(node.Children, childNode)
			}
		}
	}

	return node
}

// FlattenTree flattens a forest of DepNodes into a list for rendering.
func FlattenTree(roots []*DepNode) []FlatDepEntry {
	var entries []FlatDepEntry
	for i, root := range roots {
		flattenNode(root, "", i == len(roots)-1, &entries)
	}
	return entries
}

func flattenNode(node *DepNode, prefix string, isLast bool, entries *[]FlatDepEntry) {
	connector := "\u251c\u2500\u2500 " // ├──
	if isLast {
		connector = "\u2514\u2500\u2500 " // └──
	}

	displayPrefix := prefix
	if node.Depth > 0 {
		displayPrefix = prefix + connector
	}

	*entries = append(*entries, FlatDepEntry{
		Issue:  node.Issue,
		Depth:  node.Depth,
		IsLast: isLast,
		Prefix: displayPrefix,
	})

	childPrefix := prefix
	if node.Depth > 0 {
		if isLast {
			childPrefix = prefix + "    "
		} else {
			childPrefix = prefix + "\u2502   " // │
		}
	}

	for i, child := range node.Children {
		flattenNode(child, childPrefix, i == len(node.Children)-1, entries)
	}
}
