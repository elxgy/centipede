# Centipede - Intelligent Code Indexing and Search

## Project Overview

Centipede is a Go-based intelligent code indexing and sear### Required Libraries

### Core Dependencies

```go
// go.mod
module github.com/Cabritto-Corps/centipede

go 1.25.1

require (
    // AI Integration
    google.golang.org/genai v1.25.0
    
    // Search and Indexing
    github.com/blevesearch/bleve/v2 v2.5.3rages Google's Gemini 2.5 Flash API to provide contextual, AI-powered explanations and guidance about your codebase. It crawls project directories, indexes code at the function level, and uses similarity search to provide relevant context for answering questions about how code works and implementation approaches.

## Core Architecture

### High-Level Components

1. **Code Crawler & Parser** - Recursively traverses directories and parses source files
2. **Function Extractor** - Identifies and extracts function definitions with metadata
3. **Indexer** - Uses Bleve for full-text search and similarity matching
4. **Storage Layer** - Persistent storage for code chunks and metadata
5. **Similarity Engine** - Context and relevance search for query processing
6. **AI Interface** - Integration with Gemini 2.5 Flash API
7. **CLI Interface** - Command-line interface for user interactions

## Project Structure

```
centipede/
├── cmd/
│   └── centipede/
│       └── main.go                 # CLI entry point
├── internal/
│   ├── crawler/
│   │   ├── crawler.go             # Directory traversal logic
│   │   ├── parser.go              # Source code parsing
│   │   └── extractor.go           # Function extraction
│   ├── indexer/
│   │   ├── indexer.go             # Bleve index management
│   │   ├── similarity.go          # Similarity search algorithms
│   │   └── schema.go              # Index schema definitions
│   ├── storage/
│   │   ├── storage.go             # Storage interface
│   │   ├── sqlite.go              # SQLite implementation
│   │   └── models.go              # Data models
│   ├── ai/
│   │   ├── client.go              # Gemini API client
│   │   ├── context.go             # Context preparation
│   │   └── query.go               # Query processing
│   └── config/
│       ├── config.go              # Configuration management
│       └── defaults.go            # Default settings
├── pkg/
│   └── types/
│       ├── chunk.go               # CodeChunk and related types
│       ├── query.go               # Query types
│       └── response.go            # Response types
├── docs/
│   ├── api.md                     # API documentation
│   ├── architecture.md            # Architecture details
│   └── usage.md                   # Usage examples
├── .env.example                   # Environment variables template
├── .gitignore                     # Git ignore rules
├── go.mod                         # Go module definition
├── go.sum                         # Go module checksums
├── Makefile                       # Build automation
├── README.md                      # Project overview
└── PROJECT.md                     # This file
```

## Core Data Models

### CodeChunk Structure (Enhanced)

```go
type CodeChunk struct {
    ID              string            `json:"id" db:"id"`
    FilePath        string            `json:"file_path" db:"file_path"`
    FuncName        string            `json:"func_name" db:"func_name"`
    StartLine       int               `json:"start_line" db:"start_line"`
    EndLine         int               `json:"end_line" db:"end_line"`
    Content         string            `json:"content" db:"content"`
    FunctionsCalled []string          `json:"functions_called" db:"functions_called"`
    
    // Enhanced metadata
    Language        string            `json:"language" db:"language"`
    Package         string            `json:"package" db:"package"`
    Signature       string            `json:"signature" db:"signature"`
    DocString       string            `json:"doc_string" db:"doc_string"`
    Complexity      int               `json:"complexity" db:"complexity"`
    Dependencies    []string          `json:"dependencies" db:"dependencies"`
    Tags            []string          `json:"tags" db:"tags"`
    
    // Indexing metadata
    Hash            string            `json:"hash" db:"hash"`
    LastModified    time.Time         `json:"last_modified" db:"last_modified"`
    IndexedAt       time.Time         `json:"indexed_at" db:"indexed_at"`
    
    // Search relevance
    Embedding       []float32         `json:"embedding,omitempty" db:"-"`
    SearchScore     float64           `json:"search_score,omitempty" db:"-"`
}
```

### Additional Models

```go
type FileMetadata struct {
    Path         string    `json:"path" db:"path"`
    Hash         string    `json:"hash" db:"hash"`
    LastModified time.Time `json:"last_modified" db:"last_modified"`
    Language     string    `json:"language" db:"language"`
    Size         int64     `json:"size" db:"size"`
}

type ProjectState struct {
    RootPath      string    `json:"root_path" db:"root_path"`
    LastIndexed   time.Time `json:"last_indexed" db:"last_indexed"`
    TotalFiles    int       `json:"total_files" db:"total_files"`
    TotalChunks   int       `json:"total_chunks" db:"total_chunks"`
    Version       string    `json:"version" db:"version"`
}

type SearchQuery struct {
    Text           string            `json:"text"`
    Language       []string          `json:"language,omitempty"`
    FilePath       []string          `json:"file_path,omitempty"`
    FunctionName   []string          `json:"function_name,omitempty"`
    Tags           []string          `json:"tags,omitempty"`
    Limit          int               `json:"limit"`
    MinScore       float64           `json:"min_score"`
    ContextWindow  int               `json:"context_window"`
}
```

## Required Libraries

### Core Dependencies

```go
// go.mod
module github.com/your-org/centipede

go 1.21

require (
    // AI Integration
    google.golang.org/genai v1.25.0
    
    // Search and Indexing
    github.com/blevesearch/bleve/v2 v2.3.10
    github.com/blevesearch/bleve_index_api v1.0.6
    
    // Database
    github.com/jmoiron/sqlx v1.3.5
    github.com/mattn/go-sqlite3 v1.14.17
    
    // Code Parsing - Native Go support
    go/ast
    go/parser
    go/token
    github.com/smacker/go-tree-sitter v0.0.0-20240827094217-dd81d9e9be82  // For Python parsing
    
    // Configuration and CLI
    github.com/joho/godotenv v1.5.1
    github.com/spf13/viper v1.21.0
    github.com/spf13/cobra v1.10.1
    
    // Utilities
    github.com/sirupsen/logrus v1.9.3
    github.com/bmatcuk/doublestar/v4 v4.9.1  // For glob pattern matching
)
```

## Key Features Implementation

### 1. Incremental Indexing Strategy

- **File Hash Tracking**: Store SHA-256 hash of each file to detect changes
- **Timestamp Comparison**: Compare file modification times
- **Dependency Tracking**: Re-index dependent functions when dependencies change
- **Batch Processing**: Process multiple files in batches for efficiency

### 2. Similarity Search Engine

- **Multiple Search Methods**:
  - Full-text search using Bleve
  - Semantic similarity using embeddings
  - Function signature matching
  - Call graph analysis

### 3. Context Preparation for AI

- **Relevance Ranking**: Score and rank code chunks by relevance
- **Context Window Management**: Fit relevant chunks within token limits
- **Code Relationship Mapping**: Include related functions and dependencies
- **Query Enhancement**: Expand queries with related terms and concepts

### 4. AI Role and Capabilities

Centipede uses Gemini 2.5 Flash specifically for:
- **Code Explanation**: Explaining how existing code works and what it does
- **Architecture Guidance**: Describing code patterns and architectural decisions
- **Implementation Guidance**: Suggesting approaches and best practices
- **Troubleshooting Help**: Helping understand errors and issues
- **Documentation**: Generating explanations for complex code sections

**Key Configuration Features**:
- **Thinking Mode Disabled**: For optimal performance in code explanation tasks
- **Temperature 0.1**: Low randomness for consistent, factual responses
- **32K Token Context**: Large context window for comprehensive code analysis

**Note**: The AI is configured for explanation and guidance only - it does not generate new code.

### 5. Language Support

- **Go**: Native support using go/ast for parsing
- **Python**: Tree-sitter based parsing for Python files using go-tree-sitter
- **Language Detection**: Automatic detection based on file extensions (.go, .py)
- **Excluded Files**: Configurable patterns to exclude vendor, test, and build artifacts
- **Future**: Extensible architecture for additional languages

## Configuration

### Environment Variables

```bash
# .env
GEMINI_API_KEY=your_gemini_api_key
CENTIPEDE_AI_API_KEY=your_gemini_api_key  # Alternative to GEMINI_API_KEY
CENTIPEDE_STORAGE_DB_PATH=./data/centipede.db
CENTIPEDE_STORAGE_INDEX_PATH=./data/index
CENTIPEDE_LOGGING_LEVEL=info
CENTIPEDE_AI_MAX_TOKENS=32000
CENTIPEDE_SEARCH_SIMILARITY_THRESHOLD=0.7
CENTIPEDE_AI_THINKING_BUDGET=0  # Disable thinking mode for performance
```

### Configuration File Structure

```yaml
# config.yaml
project:
  root_path: "."
  exclude_patterns:
    - "vendor/*"
    - "*.test"
    - ".git/*"
    - "node_modules/*"
    - "__pycache__/*"
    - "*.pyc"
    - ".pytest_cache/*"
  
indexing:
  batch_size: 100
  max_file_size: 1048576  # 1MB
  languages:
    - go
    - python
  workers: 4
  
search:
  max_results: 50
  similarity_threshold: 0.7
  context_window: 10
  
ai:
  model: "gemini-2.5-flash"
  max_tokens: 32000
  temperature: 0.1
  thinking_budget: 0  # Disabled for optimal performance

storage:
  db_path: "./data/centipede.db"
  index_path: "./data/index"

logging:
  level: "info"
  format: "text"
```

## CLI Commands Structure

```bash
# Initialize project
centipede init [path]

# Index the project
centipede index [--incremental] [--path=.]

# Search and query
centipede search "how to implement authentication"
centipede ask "explain the user login flow"

# Management commands
centipede status                    # Show indexing status
centipede clean                     # Clean index and cache
centipede reindex                   # Full reindex
centipede watch                     # Watch for file changes

# Configuration
centipede config get
centipede config set key=value
```

## Performance Considerations

### Indexing Performance
- Parallel file processing using goroutines
- Memory-efficient streaming for large files
- Incremental updates to minimize reprocessing
- Background indexing with file watching

### Search Performance
- Bleve index optimization
- Caching of frequent queries
- Pre-computed embeddings for functions
- Query result pagination

### Memory Management
- Streaming file processing
- Chunked database operations
- Configurable batch sizes
- Garbage collection optimization

## Testing Strategy

### Unit Tests
- Function extraction accuracy
- Search relevance ranking
- Incremental indexing logic
- AI context preparation

### Integration Tests
- End-to-end indexing workflows
- API integration with Gemini
- Database consistency
- Multi-language parsing

### Performance Tests
- Large codebase indexing
- Search response times
- Memory usage profiling
- Concurrent operation handling

## Development Phases

### ✅ Phase 1: Core Infrastructure (COMPLETED)
1. ✅ Basic project structure
2. ✅ Go code parsing and function extraction
3. ✅ SQLite storage implementation
4. ✅ Basic Bleve indexing

### ✅ Phase 2: Search Implementation (COMPLETED)
1. ✅ Full-text search functionality
2. ✅ Similarity scoring algorithms
3. ✅ Context preparation for AI
4. ✅ Basic CLI interface

### ✅ Phase 3: AI Integration (COMPLETED)
1. ✅ Gemini API integration using googleapis/go-genai v1.25.0
2. ✅ Query processing pipeline
3. ✅ Response formatting
4. ✅ Error handling and retry logic
5. ✅ Thinking mode configuration for optimal performance

### ✅ Phase 4: Advanced Features (COMPLETED)
1. ✅ Incremental indexing with file hash tracking
2. ✅ Multi-language support (Go, Python)
3. ✅ Deleted file cleanup from indexes
4. ✅ Performance optimization with disabled thinking mode
5. ✅ Configuration centralization

### 🚀 Current Status: Production Ready
- ✅ Comprehensive testing and validation
- ✅ Complete documentation
- ✅ Performance optimization
- ✅ Security considerations implemented
- ✅ Migration to latest official Google AI SDK

## Security Considerations

- API key management and encryption
- Input sanitization for AI queries
- Rate limiting for API calls
- Local data storage security
- Code privacy and data retention policies