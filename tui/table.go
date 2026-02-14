package tui

import (
	"fmt"
	"strings"

	"github.com/a1yama/gh-repo-clean/github"
)

func renderRepoTable(repos []github.Repository, selected map[int]bool, cursor int, width int, searchQuery string, filterLabel string) string {
	var b strings.Builder

	// Header
	total := len(repos)
	selCount := len(selected)
	header := fmt.Sprintf("  gh-repo-clean — %d repos", total)
	if selCount > 0 {
		header += fmt.Sprintf(" (%d selected)", selCount)
	}
	if searchQuery != "" {
		header += fmt.Sprintf("  [search: %s]", searchQuery)
	}
	if filterLabel != "" {
		header += fmt.Sprintf("  [filter: %s]", filterLabel)
	}
	b.WriteString(titleStyle.Render(header))
	b.WriteString("\n\n")

	// Column header
	colHeader := fmt.Sprintf("  %-3s %-40s %-12s %-12s %-6s %-5s %s",
		"", "NAME", "OWNER", "PRs(O/C/M)", "VIS", "FORK", "UPDATED")
	b.WriteString(headerStyle.Width(width).Render(colHeader))
	b.WriteString("\n")

	if len(repos) == 0 {
		b.WriteString("\n  No repositories found.\n")
		return b.String()
	}

	// Rows
	for i, repo := range repos {
		check := "  "
		if selected[i] {
			check = checkedStyle.Render("✓ ")
		} else {
			check = uncheckedStyle.Render("  ")
		}

		vis := "pub"
		if repo.IsPrivate {
			vis = "prv"
		}

		fork := " "
		if repo.IsFork {
			fork = "✓"
		}

		name := repo.Name
		if len(name) > 38 {
			name = name[:35] + "..."
		}

		owner := repo.Owner.Login
		if len(owner) > 10 {
			owner = owner[:10]
		}

		prStr := formatPRSummary(repo.PRSummary)
		updated := repo.UpdatedAt.Format("2006-01-02")

		row := fmt.Sprintf("  %s %-40s %-12s %-12s %-6s %-5s %s",
			check, name, owner, prStr, vis, fork, updated)

		if i == cursor {
			row = cursorStyle.Width(width).Render(row)
		}

		b.WriteString(row)
		b.WriteString("\n")
	}

	return b.String()
}

func formatPRSummary(pr github.PRSummary) string {
	open := fmt.Sprintf("%d", pr.Open)
	closed := fmt.Sprintf("%d", pr.Closed)
	merged := fmt.Sprintf("%d", pr.Merged)

	if pr.Open > 0 {
		open = prOpenStyle.Render(open)
	}
	if pr.Closed > 0 {
		closed = prClosedStyle.Render(closed)
	}
	if pr.Merged > 0 {
		merged = prMergedStyle.Render(merged)
	}

	return fmt.Sprintf("%s/%s/%s", open, closed, merged)
}
