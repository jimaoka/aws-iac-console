package github

// FileContent represents a file to be committed.
type FileContent struct {
	Path    string
	Content []byte
}

// PRRequest represents a request to create a branch and pull request.
type PRRequest struct {
	BranchName string
	CommitMsg  string
	Title      string
	Body       string
	Files      []FileContent
	Labels     []string
}

// DeletePRRequest represents a request to delete files via a pull request.
type DeletePRRequest struct {
	BranchName string
	CommitMsg  string
	Title      string
	Body       string
	FilePaths  []string // paths to delete
	Labels     []string
}

// PRResult represents the result of a pull request creation.
type PRResult struct {
	Number int
	URL    string
	Branch string
}
