package identity

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials/stscreds"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/hi120ki/devin-enterprise-search/internal/env"
	"golang.org/x/oauth2"
	"google.golang.org/api/impersonate"
)

type AwsConfigParams struct {
	ServiceAccountEmail string
	Audience            string
	RoleARN             string
	Region              string
}

func NewAws(ctx context.Context, environment env.Environment, params *AwsConfigParams) (aws.Config, error) {
	if environment == env.EnvironmentDevelopment {
		awsConfig, err := NewAwsConfig(ctx, params.Region)
		if err != nil {
			return aws.Config{}, fmt.Errorf("failed to initialize AWS Config: %w", err)
		}
		if err := VerifyAWSAccess(ctx, awsConfig); err != nil {
			return aws.Config{}, fmt.Errorf("failed to verify AWS access: %w", err)
		}
		return awsConfig, nil
	}
	if environment == env.EnvironmentProduction {
		awsConfig, err := NewAwsConfigFromGCP(
			ctx,
			&AwsConfigParams{
				ServiceAccountEmail: params.ServiceAccountEmail,
				Audience:            params.Audience,
				RoleARN:             params.RoleARN,
				Region:              params.Region,
			},
		)
		if err != nil {
			return aws.Config{}, fmt.Errorf("failed to get AWS config: %w", err)
		}
		if err := VerifyAWSAccess(ctx, awsConfig); err != nil {
			return aws.Config{}, fmt.Errorf("failed to verify AWS access: %w", err)
		}
		return awsConfig, nil
	}
	return aws.Config{}, fmt.Errorf("unsupported environment: %s", environment)
}

func NewAwsConfig(ctx context.Context, region string) (aws.Config, error) {
	awsConfig, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
	)
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to load AWS config: %w", err)
	}
	return awsConfig, nil
}

func NewAwsConfigFromGCP(ctx context.Context, params *AwsConfigParams) (aws.Config, error) {
	tokenSource, err := impersonate.IDTokenSource(ctx, impersonate.IDTokenConfig{
		TargetPrincipal: params.ServiceAccountEmail,
		Audience:        params.Audience,
		IncludeEmail:    true,
	})
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to create ID token source: %w", err)
	}

	awsConfig, err := config.LoadDefaultConfig(
		ctx,
		config.WithDefaultRegion(params.Region),
		config.WithCredentialsProvider(
			stscreds.NewWebIdentityRoleProvider(
				sts.NewFromConfig(aws.Config{Region: params.Region}),
				params.RoleARN,
				&tokenRetriever{tokenSource: tokenSource},
			),
		),
	)
	if err != nil {
		return aws.Config{}, fmt.Errorf("failed to load default config: %w", err)
	}

	return awsConfig, err
}

type tokenRetriever struct {
	tokenSource oauth2.TokenSource
}

func (tr *tokenRetriever) GetIdentityToken() ([]byte, error) {
	token, err := tr.tokenSource.Token()
	if err != nil {
		return nil, err
	}
	return []byte(token.AccessToken), nil
}

func VerifyAWSAccess(ctx context.Context, awsConfig aws.Config) error {
	stsClient := sts.NewFromConfig(awsConfig)

	_, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return fmt.Errorf("failed to get caller identity: %w", err)
	}

	return nil
}
