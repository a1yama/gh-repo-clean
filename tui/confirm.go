package tui

import (
	"fmt"
	"strings"

	"github.com/a1yama/gh-repo-clean/github"
)

func renderConfirm(repos []github.Repository, input string, width int) string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(dangerStyle.Render(fmt.Sprintf("  ⚠ DELETE %d REPOSITORIES", len(repos))))
	b.WriteString("\n\n")
	b.WriteString("  The following repositories will be permanently deleted:\n\n")

	hasOpenPR := false
	for i, repo := range repos {
		openPR := ""
		if repo.PRSummary.Open > 0 {
			openPR = warningStyle.Render(fmt.Sprintf("  (%d open PRs!)", repo.PRSummary.Open))
			hasOpenPR = true
		} else {
			openPR = dimStyle.Render("  (0 open PRs)")
		}
		b.WriteString(fmt.Sprintf("  %3d. %s%s\n", i+1, repo.NameWithOwner, openPR))
	}

	if hasOpenPR {
		b.WriteString("\n")
		b.WriteString(warningStyle.Render("  ⚠ WARNING: Some repositories have open pull requests!"))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(dangerStyle.Render("  This action CANNOT be undone."))
	b.WriteString("\n\n")

	expected := confirmPhrase(len(repos))
	b.WriteString(fmt.Sprintf("  Type \"%s\" to confirm: %s", expected, input))
	b.WriteString("\n")

	return b.String()
}

func confirmPhrase(count int) string {
	return fmt.Sprintf("delete %d repos", count)
}

func renderDeleteProgress(results []github.DeleteResult, total int) string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString(titleStyle.Render("  Deleting repositories..."))
	b.WriteString("\n\n")

	successCount := 0
	failCount := 0

	for _, r := range results {
		if r.Success {
			successCount++
			b.WriteString(fmt.Sprintf("  %s %s\n", successStyle.Render("✓"), r.Repo))
		} else {
			failCount++
			b.WriteString(fmt.Sprintf("  %s %s — %s\n", dangerStyle.Render("✗"), r.Repo, r.Error))
		}
	}

	remaining := total - len(results)
	if remaining > 0 {
		b.WriteString(fmt.Sprintf("\n  Processing... %d/%d\n", len(results), total))
	} else {
		b.WriteString("\n")
		b.WriteString(fmt.Sprintf("  Done: %s, %s\n",
			successStyle.Render(fmt.Sprintf("%d deleted", successCount)),
			dangerStyle.Render(fmt.Sprintf("%d failed", failCount))))
	}

	return b.String()
}
