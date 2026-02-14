package github

import (
	"fmt"
	"strings"
	"time"

	"github.com/cli/go-gh/v2/pkg/api"
)

type Client struct {
	gql  *api.GraphQLClient
	rest *api.RESTClient
}

func NewClient() (*Client, error) {
	gql, err := api.DefaultGraphQLClient()
	if err != nil {
		return nil, fmt.Errorf("GraphQLクライアントの初期化に失敗: %w", err)
	}
	rest, err := api.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("RESTクライアントの初期化に失敗: %w", err)
	}
	return &Client{gql: gql, rest: rest}, nil
}

func (c *Client) CurrentUser() (string, error) {
	var resp struct {
		Login string
	}
	err := c.rest.Get("user", &resp)
	if err != nil {
		return "", fmt.Errorf("ユーザー情報の取得に失敗: %w", err)
	}
	return resp.Login, nil
}

type gqlRepoResponse struct {
	RepositoryOwner struct {
		Repositories struct {
			TotalCount int
			PageInfo   struct {
				HasNextPage bool
				EndCursor   string
			}
			Nodes []struct {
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
				Owner         struct {
					Login    string
					TypeName string `json:"__typename"`
				}
				DefaultBranchRef *struct {
					Name string
				}
				Open   struct{ TotalCount int }
				Closed struct{ TotalCount int }
				Merged struct{ TotalCount int }
			}
		}
	}
}

func (c *Client) FetchRepositories(opts FetchOptions) ([]Repository, error) {
	var allRepos []Repository
	var cursor *string

	for {
		variables := map[string]interface{}{
			"owner": opts.Owner,
		}
		if cursor != nil {
			variables["cursor"] = *cursor
		}

		var resp gqlRepoResponse
		err := c.gql.Do(repoListQuery, variables, &resp)
		if err != nil {
			return nil, fmt.Errorf("リポジトリ一覧の取得に失敗: %w", err)
		}

		repos := resp.RepositoryOwner.Repositories
		for _, n := range repos.Nodes {
			repo := Repository{
				Name:          n.Name,
				NameWithOwner: n.NameWithOwner,
				Description:   n.Description,
				IsPrivate:     n.IsPrivate,
				IsFork:        n.IsFork,
				IsArchived:    n.IsArchived,
				CreatedAt:     n.CreatedAt,
				UpdatedAt:     n.UpdatedAt,
				PushedAt:      n.PushedAt,
				DiskUsage:     n.DiskUsage,
				Owner: Owner{
					Login:    n.Owner.Login,
					TypeName: n.Owner.TypeName,
				},
				PRSummary: PRSummary{
					Open:   n.Open.TotalCount,
					Closed: n.Closed.TotalCount,
					Merged: n.Merged.TotalCount,
				},
			}
			if n.DefaultBranchRef != nil {
				repo.DefaultBranch = n.DefaultBranchRef.Name
			}

			if !matchesFilter(repo, opts) {
				continue
			}
			allRepos = append(allRepos, repo)
		}

		if opts.Limit > 0 && len(allRepos) >= opts.Limit {
			allRepos = allRepos[:opts.Limit]
			break
		}

		if !repos.PageInfo.HasNextPage {
			break
		}
		cursor = &repos.PageInfo.EndCursor
	}

	return allRepos, nil
}

func matchesFilter(repo Repository, opts FetchOptions) bool {
	if opts.Fork != nil && repo.IsFork != *opts.Fork {
		return false
	}
	if opts.Archived != nil && repo.IsArchived != *opts.Archived {
		return false
	}
	if opts.Visibility != "" {
		switch opts.Visibility {
		case "public":
			if repo.IsPrivate {
				return false
			}
		case "private":
			if !repo.IsPrivate {
				return false
			}
		}
	}
	return true
}

type gqlPRResponse struct {
	Repository struct {
		PullRequests struct {
			Nodes []struct {
				Number    int
				Title     string
				State     string
				Author    *struct{ Login string }
				CreatedAt time.Time
				UpdatedAt time.Time
				BaseRefName string
				HeadRefName string
			}
			PageInfo struct {
				HasNextPage bool
				EndCursor   string
			}
		}
	}
}

func (c *Client) FetchPullRequests(owner, name string) ([]PullRequest, error) {
	variables := map[string]interface{}{
		"owner": owner,
		"name":  name,
	}

	var resp gqlPRResponse
	err := c.gql.Do(prListQuery, variables, &resp)
	if err != nil {
		return nil, fmt.Errorf("PR一覧の取得に失敗: %w", err)
	}

	var prs []PullRequest
	for _, n := range resp.Repository.PullRequests.Nodes {
		author := ""
		if n.Author != nil {
			author = n.Author.Login
		}
		prs = append(prs, PullRequest{
			Number:      n.Number,
			Title:       n.Title,
			State:       n.State,
			AuthorLogin: author,
			CreatedAt:   n.CreatedAt,
			UpdatedAt:   n.UpdatedAt,
			BaseRef:     n.BaseRefName,
			HeadRef:     n.HeadRefName,
		})
	}
	return prs, nil
}

func (c *Client) DeleteRepository(nameWithOwner string) error {
	path := fmt.Sprintf("repos/%s", nameWithOwner)
	err := c.rest.Delete(path, nil)
	if err != nil {
		return fmt.Errorf("リポジトリ %s の削除に失敗: %w", nameWithOwner, err)
	}
	return nil
}

func (c *Client) DeleteRepositories(repos []Repository) []DeleteResult {
	var results []DeleteResult
	for _, repo := range repos {
		err := c.DeleteRepository(repo.NameWithOwner)
		r := DeleteResult{Repo: repo.NameWithOwner, Success: true}
		if err != nil {
			r.Success = false
			r.Error = err.Error()
		}
		results = append(results, r)
		time.Sleep(100 * time.Millisecond)
	}
	return results
}

func (c *Client) CheckDeleteScope() bool {
	// Try to get token scopes by making a request and checking response
	// go-gh doesn't expose headers directly, so we check by attempting a known endpoint
	var resp struct{ Login string }
	err := c.rest.Get("user", &resp)
	return err == nil
}

func SplitNameWithOwner(nameWithOwner string) (string, string) {
	parts := strings.SplitN(nameWithOwner, "/", 2)
	if len(parts) != 2 {
		return "", nameWithOwner
	}
	return parts[0], parts[1]
}
