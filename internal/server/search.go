package server

import (
	"context"
	"fmt"

	"github.com/hi120ki/devin-enterprise-search/internal/aws/vector"
	"github.com/hi120ki/devin-enterprise-search/internal/gemini"
	"github.com/hi120ki/devin-enterprise-search/internal/wiki"
)

type Server interface {
	Search(ctx context.Context, query string) (*SearchResult, error)
}

type server struct {
	gemini gemini.Gemini
	vector vector.VectorSearch
	wiki   wiki.Wiki
}

func NewServer(g gemini.Gemini, v vector.VectorSearch, w wiki.Wiki) Server {
	return &server{
		gemini: g,
		vector: v,
		wiki:   w,
	}
}

type SearchResult struct {
	Query         string
	VectorQuery   string
	TopResults    []VectorResult
	SearchedRepos []string
	Answer        string
	Error         string
}

type VectorResult struct {
	Key      string
	Distance float64
}

func (s *server) Search(ctx context.Context, query string) (*SearchResult, error) {
	result := &SearchResult{
		Query: query,
	}

	// Generate query string
	vectorQuery, err := s.gemini.GenerateQueryString(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query string: %w", err)
	}
	result.VectorQuery = vectorQuery

	// Generate embedding
	embedding, err := s.gemini.GenerateEmbedding(ctx, vectorQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// Search vector database
	results, err := s.vector.SearchVector(ctx, embedding, 10)
	if err != nil {
		return nil, fmt.Errorf("failed to search vector: %w", err)
	}

	if len(results) == 0 {
		result.Answer = "No results found."
		return result, nil
	}

	// Convert results
	for _, r := range results {
		result.TopResults = append(result.TopResults, VectorResult{
			Key:      r.Key,
			Distance: float64(r.Distance),
		})
	}

	// Extract unique repository names
	repoSet := make(map[string]bool)
	for _, r := range results {
		repoSet[r.Key] = true
	}

	repos := make([]string, 0, len(repoSet))
	for repo := range repoSet {
		repos = append(repos, repo)
	}

	result.SearchedRepos = repos

	// Ask question to Devin Wiki MCP
	answer, err := s.wiki.AskQuestion(ctx, repos, query)
	if err != nil {
		return nil, fmt.Errorf("failed to ask question: %w", err)
	}

	result.Answer = answer

	return result, nil
}
