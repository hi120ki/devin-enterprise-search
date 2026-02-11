package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hi120ki/devin-enterprise-search/internal/aws/identity"
	"github.com/hi120ki/devin-enterprise-search/internal/aws/vector"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"github.com/hi120ki/devin-enterprise-search/internal/gemini"
	"github.com/hi120ki/devin-enterprise-search/internal/wiki"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("Usage: %s <search query>", os.Args[0])
	}

	query := os.Args[1]
	ctx := context.Background()

	cfg, err := env.Load()
	if err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	g, err := gemini.NewGemini(ctx, cfg.GCPProjectID, cfg.GeminiEnv)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	aws, err := identity.NewAws(
		ctx,
		cfg.Environment,
		&identity.AwsConfigParams{
			ServiceAccountEmail: cfg.AwsEnv.ServiceAccount,
			Audience:            cfg.AwsEnv.ServiceAccountAudience,
			RoleARN:             cfg.AwsEnv.RoleARN,
			Region:              cfg.AwsEnv.Region,
		},
	)
	if err != nil {
		log.Fatalf("Failed to get AWS config: %v", err)
	}

	vec := vector.NewVectorSearch(ctx, aws, cfg.AwsEnv)

	log.Printf("[i] Searching for: %s", query)

	vectorQuery, err := g.GenerateQueryString(ctx, query)
	if err != nil {
		log.Fatalf("Failed to generate query string: %v", err)
	}
	log.Printf("[i] Vector search query: %s", vectorQuery)

	embedding, err := g.GenerateEmbedding(ctx, vectorQuery)
	if err != nil {
		log.Fatalf("Failed to generate embedding: %v", err)
	}

	results, err := vec.SearchVector(ctx, embedding, 10)
	if err != nil {
		log.Fatalf("Failed to search vector: %v", err)
	}

	if len(results) == 0 {
		fmt.Println("No results found.")
		return
	}

	fmt.Printf("\nTop %d results:\n", len(results))
	for i, result := range results {
		fmt.Printf("%d. %s (distance: %.16f)\n", i+1, result.Key, result.Distance)
	}
	fmt.Println()

	repoSet := make(map[string]bool)
	for _, r := range results {
		repoSet[r.Key] = true
	}

	repos := make([]string, 0, len(repoSet))
	for repo := range repoSet {
		repos = append(repos, repo)
	}

	log.Printf("[i] Asking question to Devin Wiki MCP for repos: %v", repos)

	w, err := wiki.NewWiki(ctx, cfg.DevinAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Wiki client: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("Failed to close Wiki client: %v", err)
		}
	}()

	answer, err := w.AskQuestion(ctx, repos, query)
	if err != nil {
		log.Fatalf("Failed to ask question: %v", err)
	}

	fmt.Printf("\nAnswer:\n%s\n", answer)
}
