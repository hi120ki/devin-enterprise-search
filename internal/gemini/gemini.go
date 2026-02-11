package gemini

import (
	"context"
	"fmt"

	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"google.golang.org/genai"
)

type Gemini interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	GenerateQueryString(ctx context.Context, text string) (string, error)
}

type gemini struct {
	client           *genai.Client
	translationModel string
	embeddingModel   string
	dimension        int32
}

func NewGemini(ctx context.Context, projectID string, geminiEnv env.GeminiEnv) (Gemini, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Project:  projectID,
		Location: geminiEnv.EmbeddingLocation,
		Backend:  genai.BackendVertexAI,
	})
	if err != nil {
		return nil, err
	}
	return &gemini{
		client:           client,
		translationModel: geminiEnv.TranslationModel,
		embeddingModel:   geminiEnv.EmbeddingModel,
		dimension:        geminiEnv.EmbeddingDim,
	}, nil
}

func (g *gemini) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	contents := []*genai.Content{
		genai.NewContentFromText(text, genai.RoleUser),
	}
	embeddingResponse, err := g.client.Models.EmbedContent(ctx,
		g.embeddingModel,
		contents,
		&genai.EmbedContentConfig{
			OutputDimensionality: &g.dimension,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}
	return embeddingResponse.Embeddings[0].Values, nil
}

func (g *gemini) GenerateQueryString(ctx context.Context, text string) (string, error) {
	contents := []*genai.Content{
		genai.NewContentFromText("Translate the following text into English and generate 3-5 distinct search queries that express the same intent using clearly different wording and phrases. Each query must be concise and significantly different from others to maximize search coverage. Output only the queries separated by newlines, without numbering or explanations.", genai.RoleModel),
		genai.NewContentFromText(text, genai.RoleUser),
	}
	response, err := g.client.Models.GenerateContent(ctx,
		g.translationModel,
		contents,
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("failed to generate query string: %w", err)
	}
	return response.Candidates[0].Content.Parts[0].Text, nil
}
