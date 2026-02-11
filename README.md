# Devin Enterprise Search

Enterprise semantic search system for GitHub repositories powered by Go.

Accepts natural language queries and finds relevant repositories using vector similarity search across your organization's codebase.

![](doc/screenshot.jpg)

## Architecture

- **Batch Indexing** (`cmd/batch`): Fetches repository documentation via Devin Wiki MCP, generates vector embeddings, and stores them in S3 Vectors
- **Search Server** (`cmd/server`): Web UI that accepts queries, performs vector similarity search, and generates AI-powered answers
- **Search CLI** (`cmd/search`): Command-line interface for quick searches

## Tech Stack

- [Devin Wiki MCP](https://docs.devin.ai/work-with-devin/devin-mcp) - Repository documentation access
- [Amazon S3 Vectors](https://aws.amazon.com/s3/vectors/) - Vector embedding storage and search
- [Google Gemini](https://aws.amazon.com/jp/blogs/aws/introducing-amazon-s3-vectors-first-cloud-storage-with-native-vector-support-at-scale/) - Embedding generation and query translation

## Getting Started

### Prerequisites

- Go 1.24+
- AWS account with S3 Vectors enabled
- GCP project with Gemini API access
- Devin API key

### Configuration

Copy `.env.example` or create a `.env` file with the required environment variables. See `internal/env/env.go` for the full list.

### Build & Run

```bash
# Build
go build -o bin/batch ./cmd/batch
go build -o bin/server ./cmd/server
go build -o bin/search ./cmd/search

# Run batch indexing
go run ./cmd/batch

# Run search server
go run ./cmd/server

# Run search CLI
go run ./cmd/search "your search query"
```

### Linting

```bash
golangci-lint run --timeout=3m
```

## Design

See [doc/design.md](doc/design.md) for detailed architecture decisions.

## License

MIT
