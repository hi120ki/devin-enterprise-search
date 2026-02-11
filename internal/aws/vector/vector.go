package vector

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3vectors"
	s3vectorsTypes "github.com/aws/aws-sdk-go-v2/service/s3vectors/types"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
)

type VectorSearch interface {
	SearchVector(ctx context.Context, queryEmbedding []float32, topK int32) ([]*SearchVectorResult, error)
	UpdateVector(ctx context.Context, records []*UpdateVectorInput) error
}

type vectorSearch struct {
	s3VectorsClient *s3vectors.Client
	bucketName      string
	indexName       string
	maxBatch        int
}

func NewVectorSearch(ctx context.Context, awsConfig aws.Config, env env.AWSEnv) VectorSearch {
	return &vectorSearch{
		s3VectorsClient: s3vectors.NewFromConfig(awsConfig),
		bucketName:      env.VectorBucketName,
		indexName:       env.VectorIndexName,
		maxBatch:        env.VectorMaxBatchSize,
	}
}

type SearchVectorResult struct {
	Key      string
	Distance float32
}

func (v *vectorSearch) SearchVector(ctx context.Context, queryEmbedding []float32, topK int32) ([]*SearchVectorResult, error) {
	queryInput := &s3vectors.QueryVectorsInput{
		VectorBucketName: aws.String(v.bucketName),
		IndexName:        aws.String(v.indexName),
		TopK:             aws.Int32(topK),
		QueryVector:      &s3vectorsTypes.VectorDataMemberFloat32{Value: queryEmbedding},
	}

	queryResponse, err := v.s3VectorsClient.QueryVectors(ctx, queryInput)
	if err != nil {
		return nil, fmt.Errorf("failed to query vector index: %w", err)
	}

	searchResults := make([]*SearchVectorResult, 0, len(queryResponse.Vectors))
	for _, vectorItem := range queryResponse.Vectors {
		searchResult := &SearchVectorResult{
			Key:      aws.ToString(vectorItem.Key),
			Distance: aws.ToFloat32(vectorItem.Distance),
		}
		searchResults = append(searchResults, searchResult)
	}

	return searchResults, nil
}

type UpdateVectorInput struct {
	Key    string
	Values []float32
}

func (v *vectorSearch) UpdateVector(ctx context.Context, records []*UpdateVectorInput) error {
	if len(records) > v.maxBatch {
		return fmt.Errorf("number of records %d exceeds max batch size %d", len(records), v.maxBatch)
	}

	keys := make([]string, 0, len(records))
	for _, record := range records {
		keys = append(keys, record.Key)
	}

	_, _ = v.s3VectorsClient.DeleteVectors(ctx, &s3vectors.DeleteVectorsInput{
		VectorBucketName: aws.String(v.bucketName),
		IndexName:        aws.String(v.indexName),
		Keys:             keys,
	})

	inputVectors := make([]s3vectorsTypes.PutInputVector, 0, len(records))
	for _, record := range records {
		inputVectors = append(inputVectors, s3vectorsTypes.PutInputVector{
			Key:  aws.String(record.Key),
			Data: &s3vectorsTypes.VectorDataMemberFloat32{Value: record.Values},
		})
	}

	_, err := v.s3VectorsClient.PutVectors(ctx, &s3vectors.PutVectorsInput{
		VectorBucketName: aws.String(v.bucketName),
		IndexName:        aws.String(v.indexName),
		Vectors:          inputVectors,
	})
	if err != nil {
		return fmt.Errorf("failed to put vectors to index %s: %v", v.indexName, err)
	}

	return nil
}
