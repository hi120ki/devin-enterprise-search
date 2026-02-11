# Devin Enterprise Search - Design Document

## 1. Overview

Devin Enterprise Search is a semantic search system that enables natural language queries across thousands of GitHub repositories. It addresses scalability challenges in the Devin Wiki MCP by introducing a vector-based search layer that efficiently identifies relevant repositories before querying detailed documentation.

### Background

Devin Wiki MCP provides four tools for accessing repository documentation:

- `read_wiki_structure`: Get documentation topic structure
- `read_wiki_contents`: Retrieve full wiki content
- `ask_question`: Ask questions about repositories (max 10 repos)
- `list_available_repos`: List all available repositories

### Problem Statement

In enterprise environments with thousands of repositories, the existing tools face scalability challenges:

1. `list_available_repos` returns too many results to process efficiently
2. `read_wiki_contents` fetches complete wiki content per repository, making it impractical to query all repositories
3. No efficient way to identify which repositories are relevant to a user's query

## 2. Goals

- Enable fast semantic search across thousands of repositories
- Provide accurate, context-grounded answers by leveraging Devin Wiki MCP's `ask_question` tool
- Maintain answer quality and source attribution from the underlying MCP
- Support natural language queries in multiple languages

## 3. Non-Goals

- Repository-level access control (assumes all users have read access to all repositories)
- Real-time indexing (daily batch updates are sufficient)
- Custom answer generation (delegates to Devin Wiki MCP's `ask_question` tool)

## 4. Architecture

### High-Level Flow

```
User Query → Query Translation → Vector Search → Top Repositories → ask_question → Answer
```

### Components

#### 4.1 Batch Indexing (Daily)

**Initial Build:**

1. Execute `list_available_repos` via Devin Wiki MCP to get complete repository list
2. Filter out archived repositories using GitHub API
3. For each repository:
   - Fetch wiki content using `read_wiki_structure` and `read_wiki_contents`
   - Extract key sections (name, title, overview, important sections within context limits)
   - Generate embedding vector
4. Store vectors in vector database with format: `<organization>/<repository>` → embedding

**Daily Updates:**

1. Execute `list_available_repos` to get current repository list
2. Identify repositories updated since previous day using GitHub API
3. Regenerate embeddings for updated repositories only
4. Update vector database with new embeddings

#### 4.2 Search Service

When a user submits a query:

1. **Query Enhancement**: Translate query to English using LLM, generate paraphrases and variations to improve search accuracy
2. **Vector Search**: Generate query embedding and search for top 20 similar repositories
3. **Filtering**: Apply similarity threshold to narrow results to 5-10 repositories
4. **Answer Generation**: Pass filtered repository list and original query to Devin Wiki MCP's `ask_question` tool
5. **Response**: Return answer with source attribution and DeepWiki search link

### Why Delegate to `ask_question`?

Instead of generating answers independently, we leverage `ask_question` for several benefits:

- **Freshness**: Answers are generated from the latest repository content
- **Source Attribution**: Responses include wiki page references and DeepWiki search links
  - Example: `View this search on DeepWiki: https://app.devin.ai/search/network-policy-details_0000000`
- **Trustworthiness**: Answers are grounded in actual documentation with clear sources

## 5. Implementation Details

### 5.1 Embedding Model

- **Model**: Gemini `gemini-embedding-001`
- **Input Token Limit**: 2,048 tokens
- **Output Dimensions**: 128-3,072 (flexible)
  - Recommended: 768, 1536, or 3072
- **Configuration**: Set via `GCP_EMBEDDING_DIM` environment variable (default: 3072)

### 5.2 Vector Database

- **Storage**: AWS S3 Vectors
- **Index Structure**: Key-value pairs where key is `<organization>/<repository>_<index>` and value is embedding vector
- **Batch Size**: Configurable via `AWS_VECTOR_MAX_BATCH_SIZE` (default: 500)

### 5.3 Query Translation

User queries are processed through an LLM (Gemini `gemini-2.5-flash`) to:

- Translate non-English queries to English
- Generate paraphrases and alternative phrasings
- Expand technical terms and acronyms
- Improve semantic matching accuracy

## 6. Infrastructure

### Deployment Architecture

- **Batch Indexing**: Cloud Run Job (scheduled daily execution)
- **Search Interface**: Cloud Run service with Go backend + Simple HTML frontend with markdown rendering
- **Vector Storage**: AWS S3 Vectors
- **Authentication**: GCP Service Account federation to AWS IAM

### Access Control

All repositories are assumed to be readable by all users. Repository-level access control is not implemented in the initial design.

---

## 7. References

### 7.1 Embedding Model Specifications

**Model Code**: Gemini API `gemini-embedding-001`

**Supported Data Types:**

- Input: Text
- Output: Text embedding

**Token Limits:**

- Input token limit: 2,048

**Output Dimension Sizes:**

- Flexible support: 128 to 3,072
- Recommended values: 768, 1536, 3072

### 7.2 Devin Wiki MCP Tools

#### read_wiki_structure

```
Tool name: read_wiki_structure
Full name: mcp__devin__read_wiki_structure

Description:
Get a list of documentation topics for a GitHub repository.

Args:
    repoName: GitHub repository in owner/repo format (e.g. "facebook/react")

Parameters:
  • repoName (required): string
```

#### read_wiki_contents

```
Tool name: read_wiki_contents
Full name: mcp__devin__read_wiki_contents

Description:
View documentation about a GitHub repository.

Args:
    repoName: GitHub repository in owner/repo format (e.g. "facebook/react")

Parameters:
  • repoName (required): string
```

**Note:** `read_wiki_contents` cannot retrieve specific sections - it fetches the complete wiki content.

#### ask_question

```
Tool name: ask_question
Full name: mcp__devin__ask_question

Description:
Ask any question about a GitHub repository and get an AI-powered, context-grounded response.

Args:
    repoName: GitHub repository or list of repositories (max 10) in owner/repo format
    question: The question to ask about the repository

Parameters:
  • repoName (required): string or array of strings
  • question (required): string
```

#### list_available_repos

```
Tool name: list_available_repos
Full name: mcp__devin__list_available_repos

Description:
List all repositories available to query with your Devin account.
Only available in private mode (via devin.ai endpoints).
```
