package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	kms "cloud.google.com/go/kms/apiv1"
	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v82/github"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"github.com/octo-sts/app/pkg/gcpkms"
	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

type GitHub interface {
	IsArchived(ctx context.Context, repoName string) (bool, error)
	LastUpdated(ctx context.Context, repoName string) (time.Time, error)
}

type gh struct {
	client   *github.Client
	clientV4 *githubv4.Client
}

func NewGitHub(ctx context.Context, cfg env.GitHubEnv) (GitHub, error) {
	httpClient, err := newHttpClient(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create http client: %w", err)
	}

	return &gh{
		client:   github.NewClient(httpClient),
		clientV4: githubv4.NewClient(httpClient),
	}, nil
}

func newHttpClient(ctx context.Context, cfg env.GitHubEnv) (*http.Client, error) {
	if cfg.AppKMSKeyPath != "" {
		kmsClient, err := kms.NewKeyManagementClient(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to create kms client: %w", err)
		}

		signer, err := gcpkms.New(ctx, kmsClient, cfg.AppKMSKeyPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create kms signer: %w", err)
		}

		atr, err := ghinstallation.NewAppsTransportWithOptions(http.DefaultTransport, cfg.AppID, ghinstallation.WithSigner(signer))
		if err != nil {
			return nil, fmt.Errorf("failed to create ghinstallation transport: %w", err)
		}

		itr := ghinstallation.NewFromAppsTransport(atr, cfg.AppInstallationID)

		return &http.Client{Transport: itr, Timeout: 5 * time.Second}, nil
	}

	if cfg.AppPrivateKey != "" {
		itr, err := ghinstallation.NewKeyFromFile(http.DefaultTransport, cfg.AppID, cfg.AppInstallationID, cfg.AppPrivateKey)
		if err != nil {
			return nil, fmt.Errorf("failed to create ghinstallation transport: %w", err)
		}
		return &http.Client{Transport: itr, Timeout: 5 * time.Second}, nil
	}

	if cfg.Token != "" {
		return oauth2.NewClient(
			ctx, oauth2.StaticTokenSource(
				&oauth2.Token{AccessToken: cfg.Token},
			),
		), nil
	}

	return nil, fmt.Errorf("no GitHub authentication method provided")
}

func (g *gh) IsArchived(ctx context.Context, repoName string) (bool, error) {
	parts := strings.Split(repoName, "/")
	if len(parts) != 2 {
		return false, fmt.Errorf("invalid repository format: expected 'owner/repo', got '%s'", repoName)
	}
	owner, repo := parts[0], parts[1]

	repository, _, err := g.client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return false, fmt.Errorf("failed to get repository: %w", err)
	}
	return repository.GetArchived(), nil
}

func (g *gh) LastUpdated(ctx context.Context, repoName string) (time.Time, error) {
	parts := strings.Split(repoName, "/")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("invalid repository format: expected 'owner/repo', got '%s'", repoName)
	}
	owner, repo := parts[0], parts[1]

	repository, _, err := g.client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to get repository: %w", err)
	}
	return repository.GetPushedAt().Time, nil
}
