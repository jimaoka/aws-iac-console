package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port             string
	GitHubToken      string
	GitHubOwner      string
	GitHubRepo       string
	GitHubBaseBranch string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:             getEnv("PORT", "8080"),
		GitHubToken:      os.Getenv("GITHUB_TOKEN"),
		GitHubOwner:      getEnv("GITHUB_OWNER", "jimaoka"),
		GitHubRepo:       getEnv("GITHUB_REPO", "aws-rdb-iac"),
		GitHubBaseBranch: getEnv("GITHUB_BASE_BRANCH", "main"),
	}

	if cfg.GitHubToken == "" {
		return nil, fmt.Errorf("GITHUB_TOKEN is required")
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
