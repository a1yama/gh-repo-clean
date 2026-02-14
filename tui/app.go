package tui

import (
	"fmt"
	"strings"

	"github.com/a1yama/gh-repo-clean/github"
	tea "github.com/charmbracelet/bubbletea"
)

type viewState int

const (
	viewList viewState = iota
	viewDetail
	viewConfirm
	viewDeleting
	viewDone
)

type Model struct {
	client       *github.Client
	allRepos     []github.Repository
	filteredRepos []github.Repository
	selected     map[int]bool
	cursor       int
	view         viewState
	width        int
	height       int

	// search
	searching   bool
	searchQuery string

	// filter
	filterFork     *bool
	filterArchived *bool
	filterVis      string
	filterLabel    string

	// detail view
	detailRepo github.Repository
	detailPRs  []github.PullRequest
	detailLoad bool

	// confirm view
	confirmInput string
	confirmRepos []github.Repository

	// delete
	deleteResults []github.DeleteResult
	deleteTotal   int

	// status
	errMsg  string
	loading bool
}

type reposLoadedMsg struct {
	repos []github.Repository
	err   error
}

type prsLoadedMsg struct {
	prs []github.PullRequest
	err error
}

type allDeletedMsg struct {
	results []github.DeleteResult
}

func NewModel(client *github.Client, opts github.FetchOptions) Model {
	return Model{
		client:   client,
		selected: make(map[int]bool),
		loading:  true,
		width:    120,
		height:   40,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case reposLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.allRepos = msg.repos
		m.filteredRepos = msg.repos
		return m, nil

	case prsLoadedMsg:
		m.detailLoad = false
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.detailPRs = msg.prs
		return m, nil

	case allDeletedMsg:
		m.deleteResults = msg.results
		m.view = viewDone
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Global keys
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	}

	switch m.view {
	case viewList:
		return m.handleListKey(msg)
	case viewDetail:
		return m.handleDetailKey(msg)
	case viewConfirm:
		return m.handleConfirmKey(msg)
	case viewDone:
		return m.handleDoneKey(msg)
	}

	return m, nil
}

func (m Model) handleListKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.searching {
		return m.handleSearchKey(msg)
	}

	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.filteredRepos)-1 {
			m.cursor++
		}
	case "g":
		m.cursor = 0
	case "G":
		if len(m.filteredRepos) > 0 {
			m.cursor = len(m.filteredRepos) - 1
		}
	case " ":
		if len(m.filteredRepos) > 0 {
			if m.selected[m.cursor] {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = true
			}
			if m.cursor < len(m.filteredRepos)-1 {
				m.cursor++
			}
		}
	case "a":
		if len(m.selected) == len(m.filteredRepos) {
			m.selected = make(map[int]bool)
		} else {
			for i := range m.filteredRepos {
				m.selected[i] = true
			}
		}
	case "enter":
		if len(m.filteredRepos) > 0 {
			m.detailRepo = m.filteredRepos[m.cursor]
			m.detailPRs = nil
			m.detailLoad = true
			m.view = viewDetail
			return m, m.fetchPRs(m.detailRepo)
		}
	case "d":
		if len(m.selected) > 0 {
			m.confirmRepos = m.getSelectedRepos()
			m.confirmInput = ""
			m.view = viewConfirm
		}
	case "/":
		m.searching = true
		m.searchQuery = ""
	case "f":
		m.cycleFilter()
	}

	return m, nil
}

func (m Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc":
		m.searching = false
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.applySearch()
		}
	default:
		if len(msg.String()) == 1 {
			m.searchQuery += msg.String()
			m.applySearch()
		}
	}
	return m, nil
}

func (m *Model) applySearch() {
	if m.searchQuery == "" {
		m.filteredRepos = m.allRepos
		m.selected = make(map[int]bool)
		m.cursor = 0
		return
	}

	query := strings.ToLower(m.searchQuery)
	var filtered []github.Repository
	for _, repo := range m.allRepos {
		if strings.Contains(strings.ToLower(repo.Name), query) ||
			strings.Contains(strings.ToLower(repo.Description), query) {
			filtered = append(filtered, repo)
		}
	}
	m.filteredRepos = filtered
	m.selected = make(map[int]bool)
	m.cursor = 0
}

func (m *Model) cycleFilter() {
	// Cycle: all -> fork only -> archived only -> public -> private -> all
	switch m.filterLabel {
	case "":
		t := true
		m.filterFork = &t
		m.filterLabel = "fork"
	case "fork":
		m.filterFork = nil
		t := true
		m.filterArchived = &t
		m.filterLabel = "archived"
	case "archived":
		m.filterArchived = nil
		m.filterVis = "public"
		m.filterLabel = "public"
	case "public":
		m.filterVis = "private"
		m.filterLabel = "private"
	case "private":
		m.filterVis = ""
		m.filterLabel = ""
	}
	m.applyFilter()
}

func (m *Model) applyFilter() {
	var filtered []github.Repository
	for _, repo := range m.allRepos {
		if m.filterFork != nil && repo.IsFork != *m.filterFork {
			continue
		}
		if m.filterArchived != nil && repo.IsArchived != *m.filterArchived {
			continue
		}
		if m.filterVis == "public" && repo.IsPrivate {
			continue
		}
		if m.filterVis == "private" && !repo.IsPrivate {
			continue
		}
		// Apply search too
		if m.searchQuery != "" {
			query := strings.ToLower(m.searchQuery)
			if !strings.Contains(strings.ToLower(repo.Name), query) &&
				!strings.Contains(strings.ToLower(repo.Description), query) {
				continue
			}
		}
		filtered = append(filtered, repo)
	}
	m.filteredRepos = filtered
	m.selected = make(map[int]bool)
	m.cursor = 0
}

func (m Model) handleDetailKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.view = viewList
	case "d":
		m.confirmRepos = []github.Repository{m.detailRepo}
		m.confirmInput = ""
		m.view = viewConfirm
	}
	return m, nil
}

func (m Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.view = viewList
		m.confirmInput = ""
	case "backspace":
		if len(m.confirmInput) > 0 {
			m.confirmInput = m.confirmInput[:len(m.confirmInput)-1]
		}
	case "enter":
		expected := confirmPhrase(len(m.confirmRepos))
		if m.confirmInput == expected {
			m.view = viewDeleting
			m.deleteResults = nil
			m.deleteTotal = len(m.confirmRepos)
			return m, m.deleteRepos(m.confirmRepos)
		}
	default:
		if len(msg.String()) == 1 {
			m.confirmInput += msg.String()
		}
	}
	return m, nil
}

func (m Model) handleDoneKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc", "q":
		// Remove deleted repos from the list
		m.removeDeletedRepos()
		m.view = viewList
	}
	return m, nil
}

func (m *Model) removeDeletedRepos() {
	deletedSet := make(map[string]bool)
	for _, r := range m.deleteResults {
		if r.Success {
			deletedSet[r.Repo] = true
		}
	}

	var remaining []github.Repository
	for _, repo := range m.allRepos {
		if !deletedSet[repo.NameWithOwner] {
			remaining = append(remaining, repo)
		}
	}
	m.allRepos = remaining
	m.filteredRepos = remaining
	m.selected = make(map[int]bool)
	if m.cursor >= len(m.filteredRepos) && m.cursor > 0 {
		m.cursor = len(m.filteredRepos) - 1
	}
}

func (m Model) getSelectedRepos() []github.Repository {
	var repos []github.Repository
	for i := range m.filteredRepos {
		if m.selected[i] {
			repos = append(repos, m.filteredRepos[i])
		}
	}
	return repos
}

func (m Model) fetchPRs(repo github.Repository) tea.Cmd {
	return func() tea.Msg {
		owner, name := github.SplitNameWithOwner(repo.NameWithOwner)
		prs, err := m.client.FetchPullRequests(owner, name)
		return prsLoadedMsg{prs: prs, err: err}
	}
}

func (m Model) deleteRepos(repos []github.Repository) tea.Cmd {
	return func() tea.Msg {
		results := m.client.DeleteRepositories(repos)
		return allDeletedMsg{results: results}
	}
}

func FetchReposCmd(client *github.Client, opts github.FetchOptions) tea.Cmd {
	return func() tea.Msg {
		repos, err := client.FetchRepositories(opts)
		return reposLoadedMsg{repos: repos, err: err}
	}
}

func (m Model) View() string {
	if m.loading {
		return "\n  Loading repositories...\n"
	}
	if m.errMsg != "" {
		return fmt.Sprintf("\n  %s %s\n", dangerStyle.Render("Error:"), m.errMsg)
	}

	var content string

	switch m.view {
	case viewList:
		// Calculate visible area
		visibleHeight := m.height - 5
		repos := m.filteredRepos
		start := 0
		if m.cursor >= visibleHeight {
			start = m.cursor - visibleHeight + 1
		}
		end := start + visibleHeight
		if end > len(repos) {
			end = len(repos)
		}
		visible := repos[start:end]

		// Adjust cursor for visible slice
		adjustedSelected := make(map[int]bool)
		for k, v := range m.selected {
			adjustedSelected[k-start] = v
		}
		content = renderRepoTable(visible, adjustedSelected, m.cursor-start, m.width, m.searchQuery, m.filterLabel)

		// Help bar
		help := "  [space] toggle  [a] select all  [enter] detail  [d] delete  [/] search  [f] filter  [q] quit"
		if m.searching {
			help = "  Type to search, [enter/esc] done"
		}
		content += "\n" + helpStyle.Render(help)

	case viewDetail:
		content = renderDetail(m.detailRepo, m.detailPRs, m.detailLoad, m.width)
		content += "\n" + helpStyle.Render("  [esc] back  [d] delete  [q] quit")

	case viewConfirm:
		content = renderConfirm(m.confirmRepos, m.confirmInput, m.width)
		content += "\n" + helpStyle.Render("  [esc] cancel")

	case viewDeleting, viewDone:
		content = renderDeleteProgress(m.deleteResults, m.deleteTotal)
		if m.view == viewDone {
			content += "\n" + helpStyle.Render("  [enter] back to list  [q] quit")
		}
	}

	return content
}
