package github

import "time"

type Repository struct {
	Name          string
	NameWithOwner string
	Description   string
	IsPrivate     bool
	IsFork        bool
	IsArchived    bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	PushedAt      time.Time
	DiskUsage     int
	Owner         Owner
	DefaultBranch string
	PRSummary     PRSummary
}

type Owner struct {
	Login    string
	TypeName string
}

type PRSummary struct {
	Open   int
	Closed int
	Merged int
}

func (p PRSummary) Total() int {
	return p.Open + p.Closed + p.Merged
}

type PullRequest struct {
	Number      int
	Title       string
	State       string
	AuthorLogin string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	BaseRef     string
	HeadRef     string
}

type FetchOptions struct {
	Owner      string
	Fork       *bool
	Archived   *bool
	Visibility string // "public", "private", ""
	Sort       string // "updated", "created", "pushed", "name"
	Limit      int
}

type DeleteResult struct {
	Repo    string
	Success bool
	Error   string
}
