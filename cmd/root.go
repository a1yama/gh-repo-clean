package cmd

import (
	"fmt"
	"os"

	"github.com/a1yama/gh-repo-clean/github"
	"github.com/a1yama/gh-repo-clean/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var (
	owner      string
	forkOnly   bool
	archived   bool
	visibility string
	sortBy     string
	limit      int
)

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "gh-repo-clean",
		Short: "Interactively delete GitHub repositories in bulk",
		Long:  "A TUI tool to browse, inspect (with PR info), and delete GitHub repositories in bulk.",
		RunE:  run,
	}

	cmd.Flags().StringVar(&owner, "owner", "", "Repository owner (default: authenticated user)")
	cmd.Flags().BoolVar(&forkOnly, "fork", false, "Show only forked repositories")
	cmd.Flags().BoolVar(&archived, "archived", false, "Show only archived repositories")
	cmd.Flags().StringVar(&visibility, "visibility", "", "Filter by visibility (public/private)")
	cmd.Flags().StringVar(&sortBy, "sort", "updated", "Sort by (updated/created/pushed/name)")
	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of repositories to fetch (0 = all)")

	return cmd
}

func run(cmd *cobra.Command, args []string) error {
	client, err := github.NewClient()
	if err != nil {
		return fmt.Errorf("GitHub client initialization failed: %w", err)
	}

	if owner == "" {
		owner, err = client.CurrentUser()
		if err != nil {
			return fmt.Errorf("failed to get current user: %w", err)
		}
	}

	opts := github.FetchOptions{
		Owner:      owner,
		Visibility: visibility,
		Sort:       sortBy,
		Limit:      limit,
	}

	if cmd.Flags().Changed("fork") {
		opts.Fork = &forkOnly
	}
	if cmd.Flags().Changed("archived") {
		opts.Archived = &archived
	}

	model := tui.NewModel(client, opts)

	p := tea.NewProgram(model, tea.WithAltScreen())

	go func() {
		fetchCmd := tui.FetchReposCmd(client, opts)
		msg := fetchCmd()
		p.Send(msg)
	}()

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	return nil
}
