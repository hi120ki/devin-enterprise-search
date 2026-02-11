# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Devin Enterprise Search is a Go-based enterprise semantic search system that enables natural language queries across thousands of GitHub repositories. The system integrates three key technologies:

- **Devin Wiki MCP**: Provides repository documentation access via Model Context Protocol
- **AWS S3 Vectors**: Stores and searches vector embeddings
- **Google Cloud Gemini**: Generates embeddings and translates queries

The architecture consists of two main components:

1. **Batch indexing** (`cmd/batch`): Fetches repository wikis, generates embeddings, and stores them in S3 Vectors
2. **Search service** (`cmd/search`): Accepts queries, performs vector similarity search, and generates AI-powered answers

## Development Commands

### Build and Run

```bash
# Build batch indexing command
go build -o bin/batch ./cmd/batch

# Build search command
go build -o bin/search ./cmd/search

# Run batch indexing (requires .env configuration)
go run ./cmd/batch

# Run search with a query
go run ./cmd/search "your search query here"
```

### Testing and Linting

```bash
# Run golangci-lint (automatically via prek git hooks)
golangci-lint run --timeout=3m

# Format code (automatically via prek git hooks)
npx oxfmt --write

# Check for secrets (automatically via prek git hooks)
npx @secretlint/quick-start --secretlintrc .secretlintrc.json
```

### Git Hooks

This project uses [prek](https://github.com/prek-no/prek) for git hook management. The hooks are configured in `prek.toml` and include:

- `golangci-lint`: Go code linting
- `oxfmt`: Code formatting for multiple languages
- `secretlint`: Secret detection
- `gitleaks`: Git secrets scanning
- `typos`: Spell checking

To install hooks: follow prek installation instructions at the repository.

## Architecture

### Directory Structure

```
cmd/
  batch/       - Batch indexing service that generates and stores embeddings
  search/      - Search CLI that queries vectors and generates answers
internal/
  aws/
    identity/  - AWS credential management using GCP Service Account federation
    vector/    - S3 Vectors client for storing and searching embeddings
  gemini/      - Google Gemini API client for embeddings and query translation
  wiki/        - Devin Wiki MCP client wrapper
  github/      - GitHub API integration
  env/         - Environment configuration using envconfig
  logger/      - Logging utilities
terraform/
  aws/         - AWS infrastructure (S3 Vectors)
  google/      - GCP infrastructure (Service Accounts, KMS)
```

### Key Flows

**Batch Indexing Flow:**

1. `wiki.GetAvailableRepos()` - Fetches list of all available repositories
2. `wiki.ReadWikiContents(repo)` - Retrieves full wiki content for each repo
3. `gemini.GenerateEmbedding(repo + contents)` - Creates vector embedding
4. `vector.UpdateVector(batch)` - Stores embeddings in S3 Vectors (batched)

**Search Flow:**

1. `gemini.GenerateQueryString(query)` - Translates/expands user query
2. `gemini.GenerateEmbedding(queryString)` - Generates query embedding
3. `vector.SearchVector(embedding)` - Finds top-10 similar repositories
4. `wiki.AskQuestion(repos, query)` - Generates AI answer using Devin Wiki MCP

### Environment Configuration

All configuration is loaded via `internal/env/env.go` using environment variables:

**Required:**

- `DEVIN_API_KEY`: Devin API key for Wiki MCP access

**AWS Configuration:**

- `AWS_REGION` (default: ap-northeast-1)
- `AWS_VECTOR_BUCKET_NAME` (default: enterprise-search-vector-bucket)
- `AWS_VECTOR_INDEX_NAME` (default: devin)
- `AWS_ROLE_ARN`: IAM role for S3 Vectors access
- `AWS_SERVICE_ACCOUNT`: GCP service account for AWS federation
- `AWS_SERVICE_ACCOUNT_AUDIENCE`: Audience for token exchange

**GCP Configuration:**

- `GCP_PROJECT_ID`: GCP project ID
- `GCP_TRANSLATION_MODEL` (default: gemini-2.5-flash)
- `GCP_EMBEDDING_MODEL` (default: gemini-embedding-001)
- `GCP_EMBEDDING_LOCATION` (default: us-central1)
- `GCP_EMBEDDING_DIM` (default: 3072)

Create a `.env` file in the project root for local development (see `.gitignore` - .env is excluded).

### AWS-GCP Federation

This project uses GCP Service Account federation to access AWS resources:

- GCP Service Account (`AWS_SERVICE_ACCOUNT`) authenticates to AWS via OIDC
- Exchanges GCP identity token for AWS temporary credentials
- Assumes IAM role (`AWS_ROLE_ARN`) to access S3 Vectors
- See `internal/aws/identity/identity.go` for implementation

### Gemini Embedding Model

- Model: `gemini-embedding-001`
- Input token limit: 2,048
- Output dimensions: 128-3,072 (configured via `GCP_EMBEDDING_DIM`)
- Recommended dimensions: 768, 1536, or 3072

## Design Documentation

See `doc/design.md` (in Japanese) for detailed architecture decisions, including:

- Why vector search is used instead of calling `read_wiki_contents` on all repos
- Batch processing and daily update strategy
- Query translation and expansion for better search accuracy
- Integration with Devin Wiki MCP's `ask_question` tool for answer generation

## Terraform Infrastructure

Infrastructure is defined in `terraform/`:

- `terraform/aws/`: S3 Vectors bucket and IAM roles
- `terraform/google/`: GCP service accounts and KMS keys

Note: `.terraform` and `terraform.tfstate*` files are gitignored.

## Dependencies

Key Go dependencies (see `go.mod`):

- `github.com/aws/aws-sdk-go-v2` - AWS SDK for S3 Vectors
- `google.golang.org/genai` - Google Generative AI (Gemini)
- `github.com/modelcontextprotocol/go-sdk` - Model Context Protocol SDK
- `github.com/kelseyhightower/envconfig` - Environment configuration
- `github.com/google/go-github/v82` - GitHub API client
- `golang.org/x/oauth2` - OAuth2 authentication

## GitHub Workflows

See `.github/workflows/main.yaml` - Currently minimal (hello world example).
