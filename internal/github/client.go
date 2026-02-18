package github

import (
	"context"
	"fmt"

	gh "github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"
)

// GitHubClient defines the interface for GitHub operations.
type GitHubClient interface {
	ListDirectories(ctx context.Context, path string) ([]string, error)
	GetFileContent(ctx context.Context, path string) (content []byte, sha string, err error)
	CreateBranchAndPR(ctx context.Context, req *PRRequest) (*PRResult, error)
	DeleteFilesAndPR(ctx context.Context, req *DeletePRRequest) (*PRResult, error)
}

type client struct {
	gh         *gh.Client
	owner      string
	repo       string
	baseBranch string
}

// NewClient creates a new GitHub client.
func NewClient(token, owner, repo, baseBranch string) GitHubClient {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(context.Background(), ts)
	return &client{
		gh:         gh.NewClient(tc),
		owner:      owner,
		repo:       repo,
		baseBranch: baseBranch,
	}
}

func (c *client) ListDirectories(ctx context.Context, path string) ([]string, error) {
	_, dirContent, _, err := c.gh.Repositories.GetContents(ctx, c.owner, c.repo, path, &gh.RepositoryContentGetOptions{
		Ref: c.baseBranch,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list directories at %s: %w", path, err)
	}

	var dirs []string
	for _, entry := range dirContent {
		if entry.GetType() == "dir" {
			dirs = append(dirs, entry.GetName())
		}
	}
	return dirs, nil
}

func (c *client) GetFileContent(ctx context.Context, path string) ([]byte, string, error) {
	fileContent, _, _, err := c.gh.Repositories.GetContents(ctx, c.owner, c.repo, path, &gh.RepositoryContentGetOptions{
		Ref: c.baseBranch,
	})
	if err != nil {
		return nil, "", fmt.Errorf("failed to get file %s: %w", path, err)
	}
	if fileContent == nil {
		return nil, "", fmt.Errorf("path %s is not a file", path)
	}

	decoded, err := fileContent.GetContent()
	if err != nil {
		return nil, "", fmt.Errorf("failed to decode content of %s: %w", path, err)
	}
	return []byte(decoded), fileContent.GetSHA(), nil
}

func (c *client) CreateBranchAndPR(ctx context.Context, req *PRRequest) (*PRResult, error) {
	// 1. Get base branch SHA
	baseSHA, err := c.getBaseSHA(ctx)
	if err != nil {
		return nil, err
	}

	// 2. Create branch
	branchRef := "refs/heads/" + req.BranchName
	_, _, err = c.gh.Git.CreateRef(ctx, c.owner, c.repo, &gh.Reference{
		Ref: gh.String(branchRef),
		Object: &gh.GitObject{
			SHA: gh.String(baseSHA),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create branch %s: %w", req.BranchName, err)
	}

	// 3. Create tree with files
	var treeEntries []*gh.TreeEntry
	for _, f := range req.Files {
		treeEntries = append(treeEntries, &gh.TreeEntry{
			Path:    gh.String(f.Path),
			Mode:    gh.String("100644"),
			Type:    gh.String("blob"),
			Content: gh.String(string(f.Content)),
		})
	}

	tree, _, err := c.gh.Git.CreateTree(ctx, c.owner, c.repo, baseSHA, treeEntries)
	if err != nil {
		return nil, fmt.Errorf("failed to create tree: %w", err)
	}

	// 4. Create commit
	commit, _, err := c.gh.Git.CreateCommit(ctx, c.owner, c.repo, &gh.Commit{
		Message: gh.String(req.CommitMsg),
		Tree:    tree,
		Parents: []*gh.Commit{{SHA: gh.String(baseSHA)}},
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create commit: %w", err)
	}

	// 5. Update branch to point to new commit
	_, _, err = c.gh.Git.UpdateRef(ctx, c.owner, c.repo, &gh.Reference{
		Ref: gh.String(branchRef),
		Object: &gh.GitObject{
			SHA: commit.SHA,
		},
	}, false)
	if err != nil {
		return nil, fmt.Errorf("failed to update branch ref: %w", err)
	}

	// 6. Create pull request
	pr, _, err := c.gh.PullRequests.Create(ctx, c.owner, c.repo, &gh.NewPullRequest{
		Title: gh.String(req.Title),
		Body:  gh.String(req.Body),
		Head:  gh.String(req.BranchName),
		Base:  gh.String(c.baseBranch),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	// 7. Add labels if specified
	if len(req.Labels) > 0 {
		_, _, err = c.gh.Issues.AddLabelsToIssue(ctx, c.owner, c.repo, pr.GetNumber(), req.Labels)
		if err != nil {
			return nil, fmt.Errorf("failed to add labels to PR #%d: %w", pr.GetNumber(), err)
		}
	}

	return &PRResult{
		Number: pr.GetNumber(),
		URL:    pr.GetHTMLURL(),
		Branch: req.BranchName,
	}, nil
}

func (c *client) DeleteFilesAndPR(ctx context.Context, req *DeletePRRequest) (*PRResult, error) {
	// 1. Get base branch SHA
	baseSHA, err := c.getBaseSHA(ctx)
	if err != nil {
		return nil, err
	}

	// 2. Create branch
	branchRef := "refs/heads/" + req.BranchName
	_, _, err = c.gh.Git.CreateRef(ctx, c.owner, c.repo, &gh.Reference{
		Ref: gh.String(branchRef),
		Object: &gh.GitObject{
			SHA: gh.String(baseSHA),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create branch %s: %w", req.BranchName, err)
	}

	// 3. Get base commit for its tree SHA
	baseCommit, _, err := c.gh.Git.GetCommit(ctx, c.owner, c.repo, baseSHA)
	if err != nil {
		return nil, fmt.Errorf("failed to get base commit: %w", err)
	}

	// 4. Create tree that deletes files (entry with no SHA/Content removes the file)
	var treeEntries []*gh.TreeEntry
	for _, path := range req.FilePaths {
		treeEntries = append(treeEntries, &gh.TreeEntry{
			Path: gh.String(path),
			Mode: gh.String("100644"),
			Type: gh.String("blob"),
		})
	}

	tree, _, err := c.gh.Git.CreateTree(ctx, c.owner, c.repo, baseCommit.Tree.GetSHA(), treeEntries)
	if err != nil {
		return nil, fmt.Errorf("failed to create tree: %w", err)
	}

	// 5. Create commit
	commit, _, err := c.gh.Git.CreateCommit(ctx, c.owner, c.repo, &gh.Commit{
		Message: gh.String(req.CommitMsg),
		Tree:    tree,
		Parents: []*gh.Commit{{SHA: gh.String(baseSHA)}},
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create commit: %w", err)
	}

	// 6. Update branch
	_, _, err = c.gh.Git.UpdateRef(ctx, c.owner, c.repo, &gh.Reference{
		Ref: gh.String(branchRef),
		Object: &gh.GitObject{
			SHA: commit.SHA,
		},
	}, false)
	if err != nil {
		return nil, fmt.Errorf("failed to update branch ref: %w", err)
	}

	// 7. Create PR
	pr, _, err := c.gh.PullRequests.Create(ctx, c.owner, c.repo, &gh.NewPullRequest{
		Title: gh.String(req.Title),
		Body:  gh.String(req.Body),
		Head:  gh.String(req.BranchName),
		Base:  gh.String(c.baseBranch),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create PR: %w", err)
	}

	// 8. Add labels if specified
	if len(req.Labels) > 0 {
		_, _, err = c.gh.Issues.AddLabelsToIssue(ctx, c.owner, c.repo, pr.GetNumber(), req.Labels)
		if err != nil {
			return nil, fmt.Errorf("failed to add labels to PR #%d: %w", pr.GetNumber(), err)
		}
	}

	return &PRResult{
		Number: pr.GetNumber(),
		URL:    pr.GetHTMLURL(),
		Branch: req.BranchName,
	}, nil
}

func (c *client) getBaseSHA(ctx context.Context) (string, error) {
	ref, _, err := c.gh.Git.GetRef(ctx, c.owner, c.repo, "refs/heads/"+c.baseBranch)
	if err != nil {
		return "", fmt.Errorf("failed to get base branch ref: %w", err)
	}
	return ref.Object.GetSHA(), nil
}
