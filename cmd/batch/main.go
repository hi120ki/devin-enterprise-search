package main

import (
	"context"
	"fmt"
	"log"

	"github.com/hi120ki/devin-enterprise-search/internal/aws/identity"
	"github.com/hi120ki/devin-enterprise-search/internal/aws/vector"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"github.com/hi120ki/devin-enterprise-search/internal/gemini"
	"github.com/hi120ki/devin-enterprise-search/internal/github"
	"github.com/hi120ki/devin-enterprise-search/internal/wiki"
)

func main() {
	ctx := context.Background()

	cfg, err := env.Load()
	if err != nil {
		log.Fatalf("Failed to load environment: %v", err)
	}

	g, err := gemini.NewGemini(ctx, cfg.GCPProjectID, cfg.GeminiEnv)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	gh, err := github.NewGitHub(ctx, cfg.GitHub)
	if err != nil {
		log.Fatalf("Failed to create GitHub client: %v", err)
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

	w, err := wiki.NewWiki(ctx, cfg.DevinAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Wiki client: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("Failed to close Wiki client: %v", err)
		}
	}()

	repos, err := w.GetAvailableRepos()
	if err != nil {
		log.Fatalf("Failed to get available repos: %v", err)
	}

	batchSize := cfg.AwsEnv.VectorMaxBatchSize
	updateInputs := make([]*vector.UpdateVectorInput, 0, batchSize)

	for _, repoName := range repos {
		log.Printf("[i] Processing repository: %s", repoName)

		isArchived, err := gh.IsArchived(ctx, repoName)
		if err != nil {
			log.Printf("[!] Failed to check if repository is archived: %v", err)
			continue
		}
		if isArchived {
			log.Printf("[i] Skipping archived repository: %s", repoName)
			continue
		}

		contents, err := w.ReadWikiContents(ctx, repoName)
		if err != nil {
			log.Fatalf("Failed to read wiki contents for %s: %v", repoName, err)
		}

		embedding, err := g.GenerateEmbedding(ctx, fmt.Sprintf("%s %s", repoName, contents))
		if err != nil {
			log.Fatalf("Failed to generate embedding: %v", err)
		}

		updateInput := &vector.UpdateVectorInput{
			Key:    repoName,
			Values: embedding,
		}
		updateInputs = append(updateInputs, updateInput)

		if len(updateInputs) >= batchSize {
			log.Printf("[i] Sending batch of %d vectors", len(updateInputs))
			if err := vec.UpdateVector(ctx, updateInputs); err != nil {
				log.Fatalf("Failed to update vectors: %v", err)
			}
			log.Printf("[+] Successfully updated batch of %d vectors", len(updateInputs))
			updateInputs = make([]*vector.UpdateVectorInput, 0, batchSize)
		}
	}

	if len(updateInputs) > 0 {
		log.Printf("[i] Sending final batch of %d vectors", len(updateInputs))
		if err := vec.UpdateVector(ctx, updateInputs); err != nil {
			log.Fatalf("Failed to update vectors: %v", err)
		}
		log.Printf("[+] Successfully updated final batch of %d vectors", len(updateInputs))
	}
}
