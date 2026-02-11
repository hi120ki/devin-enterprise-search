package wiki

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var (
	repoNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,38}/[a-zA-Z0-9][a-zA-Z0-9._-]{0,99}$`)
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type Wiki interface {
	Close() error
	GetAvailableRepos() ([]string, error)
	ReadWikiStructure(ctx context.Context, repoName string) (string, error)
	ReadWikiContents(ctx context.Context, repoName string) (string, error)
	AskQuestion(ctx context.Context, repoNames []string, question string) (string, error)
}

type wiki struct {
	session *mcp.ClientSession
}

func NewWiki(ctx context.Context, apiKey string) (Wiki, error) {
	httpClient := &http.Client{
		Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			req.Header.Set("Authorization", "Bearer "+apiKey)
			return http.DefaultTransport.RoundTrip(req)
		}),
	}

	transport := &mcp.StreamableClientTransport{
		Endpoint:   "https://mcp.devin.ai/mcp",
		HTTPClient: httpClient,
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "devin-wiki-client",
		Version: "v0.1.0",
	}, nil)

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, err
	}

	return &wiki{session: session}, nil
}

func (w *wiki) Close() error {
	return w.session.Close()
}

func (w *wiki) GetAvailableRepos() ([]string, error) {
	return []string{
		// ToDo: Fetch dynamically from MCP when supported
	}, nil
}

func validateRepoName(repoName string) error {
	repoName = strings.TrimSpace(repoName)
	if repoName == "" {
		return errors.New("repoName cannot be empty")
	}
	if !repoNamePattern.MatchString(repoName) {
		return fmt.Errorf("invalid repoName format: %s (expected: owner/repo)", repoName)
	}
	return nil
}

func (w *wiki) ReadWikiStructure(ctx context.Context, repoName string) (string, error) {
	if err := validateRepoName(repoName); err != nil {
		return "", err
	}
	return w.callToolText(ctx, "read_wiki_structure", map[string]any{
		"repoName": repoName,
	})
}

func (w *wiki) ReadWikiContents(ctx context.Context, repoName string) (string, error) {
	if err := validateRepoName(repoName); err != nil {
		return "", err
	}
	return w.callToolText(ctx, "read_wiki_contents", map[string]any{
		"repoName": repoName,
	})
}

func (w *wiki) AskQuestion(ctx context.Context, repoNames []string, question string) (string, error) {
	if len(repoNames) == 0 {
		return "", errors.New("repoNames is required")
	}
	if len(repoNames) > 10 {
		return "", errors.New("maximum 10 repositories allowed")
	}
	for _, repoName := range repoNames {
		if err := validateRepoName(repoName); err != nil {
			return "", fmt.Errorf("invalid repository name in list: %w", err)
		}
	}
	if strings.TrimSpace(question) == "" {
		return "", errors.New("question is required")
	}
	return w.callToolText(ctx, "ask_question", map[string]any{
		"repoName": repoNames,
		"question": question,
	})
}

func (w *wiki) callToolText(ctx context.Context, name string, arguments map[string]any) (string, error) {
	result, err := w.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: arguments,
	})
	if err != nil {
		return "", err
	}

	if result.IsError {
		return "", errors.New("tool call failed")
	}

	var text strings.Builder
	for _, content := range result.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			text.WriteString(textContent.Text)
		}
	}

	return text.String(), nil
}
