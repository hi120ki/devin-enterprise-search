package env

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Env struct {
	Environment  Environment `envconfig:"ENVIRONMENT" default:"development"`
	DevinAPIKey  string      `envconfig:"DEVIN_API_KEY" required:"true"`
	GCPProjectID string      `envconfig:"GCP_PROJECT_ID" required:"true"`
	Port         string      `envconfig:"PORT" default:"8080"`
	GitHub       GitHubEnv
	GeminiEnv    GeminiEnv
	AwsEnv       AWSEnv
}

type GeminiEnv struct {
	TranslationModel  string `envconfig:"GCP_TRANSLATION_MODEL" default:"gemini-2.5-flash"`
	EmbeddingModel    string `envconfig:"GCP_EMBEDDING_MODEL" default:"gemini-embedding-001"`
	EmbeddingLocation string `envconfig:"GCP_EMBEDDING_LOCATION" default:"us-central1"`
	EmbeddingDim      int32  `envconfig:"GCP_EMBEDDING_DIM" default:"3072"`
}

type AWSEnv struct {
	Region                 string `envconfig:"AWS_REGION" default:"ap-northeast-1"`
	VectorBucketName       string `envconfig:"AWS_VECTOR_BUCKET_NAME" required:"true"`
	VectorIndexName        string `envconfig:"AWS_VECTOR_INDEX_NAME" required:"true"`
	VectorMaxBatchSize     int    `envconfig:"AWS_VECTOR_MAX_BATCH_SIZE" default:"500"`
	RoleARN                string `envconfig:"AWS_ROLE_ARN"`
	ServiceAccount         string `envconfig:"AWS_SERVICE_ACCOUNT"`
	ServiceAccountAudience string `envconfig:"AWS_SERVICE_ACCOUNT_AUDIENCE" required:"true"`
}

type GitHubEnv struct {
	Token             string `envconfig:"GITHUB_TOKEN"`
	AppID             int64  `envconfig:"GITHUB_APP_ID"`
	AppInstallationID int64  `envconfig:"GITHUB_APP_INSTALLATION_ID"`
	AppKMSKeyPath     string `envconfig:"GITHUB_APP_KMS_KEY_PATH"`
	AppPrivateKey     string `envconfig:"GITHUB_APP_PRIVATE_KEY"`
}

type Environment string

const (
	EnvironmentDevelopment Environment = "development"
	EnvironmentProduction  Environment = "production"
)

func Load() (*Env, error) {
	_ = godotenv.Load()

	var env Env
	if err := envconfig.Process("", &env); err != nil {
		return nil, fmt.Errorf("failed to process envconfig: %w", err)
	}

	return &env, nil
}
