package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/jimaoka/aws-rdb-iac-console/internal/domain"
	ghClient "github.com/jimaoka/aws-rdb-iac-console/internal/github"
	hclGen "github.com/jimaoka/aws-rdb-iac-console/internal/hcl"
	"golang.org/x/sync/errgroup"
)

// ClusterService handles cluster business logic.
type ClusterService struct {
	gh ghClient.GitHubClient
}

// NewClusterService creates a new ClusterService.
func NewClusterService(gh ghClient.GitHubClient) *ClusterService {
	return &ClusterService{gh: gh}
}

// ListClusters returns all clusters across all types, optionally filtered by type.
func (s *ClusterService) ListClusters(ctx context.Context, filterType string) ([]domain.ClusterSummary, error) {
	types := []domain.ClusterType{
		domain.ClusterTypeAuroraMySQL,
		domain.ClusterTypeRDSMySQLCluster,
		domain.ClusterTypeRDSMySQLInstance,
	}

	if filterType != "" {
		ct := domain.ClusterType(filterType)
		if !ct.IsValid() {
			return nil, domain.NewInvalidTypeError(fmt.Sprintf("invalid cluster type: %s", filterType))
		}
		types = []domain.ClusterType{ct}
	}

	g, gctx := errgroup.WithContext(ctx)
	results := make([][]domain.ClusterSummary, len(types))

	for i, ct := range types {
		i, ct := i, ct
		g.Go(func() error {
			dirs, err := s.gh.ListDirectories(gctx, string(ct))
			if err != nil {
				return fmt.Errorf("failed to list %s: %w", ct, err)
			}
			summaries := make([]domain.ClusterSummary, 0, len(dirs))
			for _, dir := range dirs {
				summaries = append(summaries, domain.ClusterSummary{
					Type:       ct,
					Identifier: dir,
				})
			}
			results[i] = summaries
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, domain.NewGitHubError(err.Error())
	}

	var all []domain.ClusterSummary
	for _, r := range results {
		all = append(all, r...)
	}
	return all, nil
}

// GetCluster returns detailed information about a specific cluster.
func (s *ClusterService) GetCluster(ctx context.Context, clusterType domain.ClusterType, identifier string) (*domain.ClusterDetail, error) {
	path := clusterType.DirPath(identifier) + "/main.tf"
	content, _, err := s.gh.GetFileContent(ctx, path)
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			return nil, domain.NewNotFoundError(fmt.Sprintf("cluster %s/%s not found", clusterType, identifier))
		}
		return nil, domain.NewGitHubError(err.Error())
	}

	result, err := hclGen.ParseMainTF(content, clusterType)
	if err != nil {
		return nil, domain.NewInternalError(fmt.Sprintf("failed to parse main.tf: %v", err))
	}

	return &domain.ClusterDetail{
		Type:       clusterType,
		Identifier: identifier,
		Params:     result.Params,
	}, nil
}

// CreateCluster generates HCL files and creates a PR for a new cluster.
func (s *ClusterService) CreateCluster(ctx context.Context, clusterType domain.ClusterType, identifier string, params map[string]interface{}) (*ghClient.PRResult, error) {
	// Check if cluster already exists
	dirPath := clusterType.DirPath(identifier) + "/main.tf"
	_, _, err := s.gh.GetFileContent(ctx, dirPath)
	if err == nil {
		return nil, domain.NewAlreadyExistsError(fmt.Sprintf("cluster %s/%s already exists", clusterType, identifier))
	}

	// Generate HCL files
	mainTF, err := hclGen.GenerateMainTF(clusterType, identifier, params)
	if err != nil {
		return nil, domain.NewInternalError(fmt.Sprintf("failed to generate main.tf: %v", err))
	}
	terragruntHCL := hclGen.GenerateTerragruntHCL()

	basePath := clusterType.DirPath(identifier)
	branchName := fmt.Sprintf("console/create-%s", identifier)

	labels := clusterLabels(string(clusterType), identifier)

	pr, err := s.gh.CreateBranchAndPR(ctx, &ghClient.PRRequest{
		BranchName: branchName,
		CommitMsg:  fmt.Sprintf("Add %s %s", clusterType, identifier),
		Title:      fmt.Sprintf("Add %s %s", clusterType, identifier),
		Body:       fmt.Sprintf("Created by aws-rdb-iac-console\n\nType: %s\nIdentifier: %s", clusterType, identifier),
		Files: []ghClient.FileContent{
			{Path: basePath + "/main.tf", Content: mainTF},
			{Path: basePath + "/terragrunt.hcl", Content: terragruntHCL},
		},
		Labels: labels,
	})
	if err != nil {
		return nil, domain.NewGitHubError(fmt.Sprintf("failed to create PR: %v", err))
	}

	return pr, nil
}

// UpdateCluster modifies specific parameters and creates a PR.
func (s *ClusterService) UpdateCluster(ctx context.Context, clusterType domain.ClusterType, identifier string, params map[string]interface{}) (*ghClient.PRResult, error) {
	// Get current main.tf
	path := clusterType.DirPath(identifier) + "/main.tf"
	content, _, err := s.gh.GetFileContent(ctx, path)
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			return nil, domain.NewNotFoundError(fmt.Sprintf("cluster %s/%s not found", clusterType, identifier))
		}
		return nil, domain.NewGitHubError(err.Error())
	}

	// Parse existing params
	parsed, err := hclGen.ParseMainTF(content, clusterType)
	if err != nil {
		return nil, domain.NewInternalError(fmt.Sprintf("failed to parse existing main.tf: %v", err))
	}

	// Merge: apply only the provided params over existing ones
	for k, v := range params {
		parsed.Params[k] = v
	}

	// Remove non-generatable keys (region is always set as var.aws_region)
	delete(parsed.Params, "region")
	delete(parsed.Params, clusterType.IdentifierKey())

	// Regenerate main.tf with merged params
	newMainTF, err := hclGen.GenerateMainTF(clusterType, identifier, parsed.Params)
	if err != nil {
		return nil, domain.NewInternalError(fmt.Sprintf("failed to generate updated main.tf: %v", err))
	}

	basePath := clusterType.DirPath(identifier)
	branchName := fmt.Sprintf("console/update-%s", identifier)

	labels := clusterLabels(string(clusterType), identifier)

	pr, err := s.gh.CreateBranchAndPR(ctx, &ghClient.PRRequest{
		BranchName: branchName,
		CommitMsg:  fmt.Sprintf("Update %s %s", clusterType, identifier),
		Title:      fmt.Sprintf("Update %s %s", clusterType, identifier),
		Body:       fmt.Sprintf("Updated by aws-rdb-iac-console\n\nType: %s\nIdentifier: %s\nChanged parameters: %v", clusterType, identifier, mapKeys(params)),
		Files: []ghClient.FileContent{
			{Path: basePath + "/main.tf", Content: newMainTF},
		},
		Labels: labels,
	})
	if err != nil {
		return nil, domain.NewGitHubError(fmt.Sprintf("failed to create PR: %v", err))
	}

	return pr, nil
}

// DeleteCluster creates a PR to delete the cluster's files.
func (s *ClusterService) DeleteCluster(ctx context.Context, clusterType domain.ClusterType, identifier string) (*ghClient.PRResult, error) {
	// Check existence
	path := clusterType.DirPath(identifier) + "/main.tf"
	content, _, err := s.gh.GetFileContent(ctx, path)
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			return nil, domain.NewNotFoundError(fmt.Sprintf("cluster %s/%s not found", clusterType, identifier))
		}
		return nil, domain.NewGitHubError(err.Error())
	}

	// Check deletion protection
	parsed, err := hclGen.ParseMainTF(content, clusterType)
	if err != nil {
		return nil, domain.NewInternalError(fmt.Sprintf("failed to parse main.tf: %v", err))
	}
	if dp, ok := parsed.Params["deletion_protection"]; ok {
		if dpBool, isBool := dp.(bool); isBool && dpBool {
			return nil, domain.NewInvalidRequestError(
				fmt.Sprintf("cluster %s/%s has deletion_protection enabled; disable it before deleting", clusterType, identifier),
			)
		}
	}

	basePath := clusterType.DirPath(identifier)
	branchName := fmt.Sprintf("console/delete-%s", identifier)

	labels := clusterLabels(string(clusterType), identifier)

	pr, err := s.gh.DeleteFilesAndPR(ctx, &ghClient.DeletePRRequest{
		BranchName: branchName,
		CommitMsg:  fmt.Sprintf("Delete %s %s", clusterType, identifier),
		Title:      fmt.Sprintf("Delete %s %s", clusterType, identifier),
		Body:       fmt.Sprintf("Deleted by aws-rdb-iac-console\n\nType: %s\nIdentifier: %s", clusterType, identifier),
		FilePaths: []string{
			basePath + "/main.tf",
			basePath + "/terragrunt.hcl",
		},
		Labels: labels,
	})
	if err != nil {
		return nil, domain.NewGitHubError(fmt.Sprintf("failed to create PR: %v", err))
	}

	return pr, nil
}

func clusterLabels(clusterType, identifier string) []string {
	return []string{
		fmt.Sprintf("type:%s", clusterType),
		fmt.Sprintf("cluster:%s", identifier),
	}
}

func mapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
