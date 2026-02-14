package tui

import (
	"fmt"
	"strings"

	"github.com/a1yama/gh-repo-clean/github"
)

func renderDetail(repo github.Repository, prs []github.PullRequest, loading bool, width int) string {
	var b strings.Builder

	header := fmt.Sprintf("  gh-repo-clean — %s", repo.NameWithOwner)
	b.WriteString(titleStyle.Render(header))
	b.WriteString("\n\n")

	// Repo info
	desc := repo.Description
	if desc == "" {
		desc = dimStyle.Render("(no description)")
	}
	b.WriteString(fmt.Sprintf("  DESCRIPTION: %s\n", desc))
	b.WriteString(fmt.Sprintf("  CREATED:     %s          UPDATED: %s\n",
		repo.CreatedAt.Format("2006-01-02"), repo.UpdatedAt.Format("2006-01-02")))

	vis := "public"
	if repo.IsPrivate {
		vis = "private"
	}
	fork := "no"
	if repo.IsFork {
		fork = "yes"
	}
	archived := ""
	if repo.IsArchived {
		archived = "  (ARCHIVED)"
	}
	b.WriteString(fmt.Sprintf("  VISIBILITY:  %-20s FORK: %s%s\n", vis, fork, archived))

	diskMB := float64(repo.DiskUsage) / 1024.0
	b.WriteString(fmt.Sprintf("  DISK USAGE:  %.1f MB\n", diskMB))
	b.WriteString(fmt.Sprintf("  OWNER:       %s (%s)\n", repo.Owner.Login, repo.Owner.TypeName))
	b.WriteString("\n")

	// PR summary
	total := repo.PRSummary.Total()
	b.WriteString(fmt.Sprintf("  PULL REQUESTS (%d total): ", total))
	b.WriteString(prOpenStyle.Render(fmt.Sprintf("%d open", repo.PRSummary.Open)))
	b.WriteString(" / ")
	b.WriteString(prClosedStyle.Render(fmt.Sprintf("%d closed", repo.PRSummary.Closed)))
	b.WriteString(" / ")
	b.WriteString(prMergedStyle.Render(fmt.Sprintf("%d merged", repo.PRSummary.Merged)))
	b.WriteString("\n")

	b.WriteString("  " + strings.Repeat("─", min(width-4, 76)) + "\n")

	if loading {
		b.WriteString("\n  Loading pull requests...\n")
		return b.String()
	}

	if len(prs) == 0 {
		b.WriteString("\n  No pull requests.\n")
		return b.String()
	}

	for _, pr := range prs {
		stateStr := formatPRState(pr.State)
		author := pr.AuthorLogin
		if author == "" {
			author = "ghost"
		}
		title := pr.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}
		b.WriteString(fmt.Sprintf("  #%-4d %-50s %s  @%-12s %s\n",
			pr.Number, title, stateStr, author, pr.UpdatedAt.Format("2006-01-02")))
	}

	return b.String()
}

func formatPRState(state string) string {
	switch state {
	case "OPEN":
		return prOpenStyle.Render("OPEN  ")
	case "CLOSED":
		return prClosedStyle.Render("CLOSED")
	case "MERGED":
		return prMergedStyle.Render("MERGED")
	default:
		return dimStyle.Render(state)
	}
}
