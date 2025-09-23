# Centipede

Centipede is a Go-based intelligent code indexing and search tool that leverages Google's Gemini 2.5 Flash API to provide contextual, AI-powered explanations and guidance about your codebase. It features a modular search architecture with multi-strategy search coordination, function-level indexing with incremental updates, and fast, context-aware search capabilities.

## Quick Start

### Prerequisites

- Go 1.25 or later
- Gemini API key from Google AI Studio

### Installation and Setup

1. Clone the repository:
```bash
git clone https://github.com/Cabritto-Corps/centipede.git
cd centipede
```

2. Build the application:
```bash
make build
```

3. Create your environment configuration:
```bash
cp .env.example .env
```

4. **IMPORTANT**: Add your Gemini API key to the `.env` file:
```bash
# Edit .env file
GEMINI_API_KEY=your_actual_gemini_api_key_here
```

**SECURITY WARNING**: Never commit your actual API key to version control. The `.env` file should remain local and never be pushed to public repositories.

### Getting a Gemini API Key

1. Visit [Google AI Studio](https://aistudio.google.com/)
2. Sign in with your Google account
3. Click "Get API Key" 
4. Create a new API key
5. Copy the key and add it to your `.env` file

### Basic Usage

1. **Index your codebase**:
```bash
./build/centipede index .
```

2. **Search for code**:
```bash
./build/centipede search "authentication function"
```

3. **Ask questions about your code**:
```bash
./build/centipede ask "How does the user login work?"
```

## Available Commands

| Command | Description |
|---------|-------------|
| `index [path]` | Index the project files (incremental by default) |
| `search <query>` | Search for code using text queries |
| `ask <question>` | Ask questions about your codebase using AI |

## Configuration

Centipede uses a hierarchical configuration system with the following precedence (highest to lowest):

1. **Environment Variables** (highest priority) - Use `CENTIPEDE_` prefix
2. **Configuration File** (`config.yaml`) - Project-specific settings  
3. **Default Values** (lowest priority) - Built-in sensible defaults

### Environment Variables (.env file)

The **only required configuration** is your Gemini API key, which must be set in your local `.env` file:

```bash
# Required: Your Gemini API key
GEMINI_API_KEY=your_actual_api_key_here

# Optional: Override any config setting with CENTIPEDE_ prefix
CENTIPEDE_AI_MODEL="gemini-2.5-flash-lite"
CENTIPEDE_AI_MAX_TOKENS=8000
CENTIPEDE_AI_TEMPERATURE=0.1
CENTIPEDE_AI_THINKING_BUDGET=0

CENTIPEDE_LOGGING_LEVEL=info
CENTIPEDE_LOGGING_FORMAT=text

CENTIPEDE_SEARCH_MAX_CONTEXT_CHUNKS=5
CENTIPEDE_SEARCH_FULL_QUERY_LIMIT=8
CENTIPEDE_SEARCH_FULL_QUERY_THRESHOLD=0.2
CENTIPEDE_SEARCH_KEYWORD_LIMIT=3
CENTIPEDE_SEARCH_KEYWORD_THRESHOLD=0.15
CENTIPEDE_SEARCH_KEYWORD_MIN_LENGTH=4
CENTIPEDE_SEARCH_MAX_KEYWORDS=4
CENTIPEDE_SEARCH_FALLBACK_LIMIT=2
CENTIPEDE_SEARCH_FALLBACK_THRESHOLD=0.1

```

### Configuration File (config.yaml)

The `config.yaml` file contains project-wide settings that can be committed to version control. **Never put API keys in this file.**

```yaml
# Project settings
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
    - "*.so"
    - "*.dll"
    - "*.exe"
    - "build/*"
    - "dist/*"
    - ".venv/*"
    - "venv/*"

indexing:
  batch_size: 100
  max_file_size: 1048576 
  languages:
    - go
    - python
  workers: 4
  mapping:
    default_analyzer: "en"
    content_field_analyzer: "en"
    func_name_field_analyzer: "keyword"
    lang_field_analyzer: "keyword"
    content_field_name: "content"
    func_name_field_name: "funcname"
    lang_field_name: "language"
    embedding_field_name: "embedding"
    code_chunk_doc_name: "CodeChunk"

search:
  max_results: 15
  similarity_threshold: 0.7
  context_window: 10
  include_locations: false
  max_context_chunks: 12        # Increased for better broad question coverage
  full_query_limit: 12         # Increased for broader search
  full_query_threshold: 0.1    # Lowered threshold for broader matching  
  keyword_limit: 8             # Increased for more keyword results
  keyword_threshold: 0.08      # Lowered for broader matching
  keyword_min_length: 3        # Reduced minimum length for broader keywords
  max_keywords: 6              # Increased keyword count
  fallback_limit: 4            # Increased fallback results 
  fallback_threshold: 0.05     # Lowered for broader fallback matching
  
  # Intelligent Search Configuration
  phrase_search_threshold: 0.15 # Lowered for broader phrase matching
  term_search_threshold: 0.08   # Lowered for broader term matching
  fuzzy_search_threshold: 0.03  # Lowered for broader fuzzy matching
  phrase_base_score: 0.8        # Base score for phrase matches
  term_base_score: 0.4          # Base score for term matches
  partial_base_score: 0.2       # Base score for partial matches
  function_name_boost: 0.2      # Score boost for function name matches
  exact_word_boost: 0.2         # Score boost for exact word matches
  frequency_boost: 0.1          # Score boost per additional occurrence
  existing_result_boost: 0.1    # Score boost for terms in existing results
  term_min_length: 3            # Minimum length for search terms
  min_results_for_fuzzy: 2      # Lowered threshold for fuzzy search activation
  max_final_results: 12         # Increased final results for broad questions
  min_score_threshold: 0.05     # Lowered minimum score threshold

  # Context Enhancement Configuration
  include_called_functions: true  # Include functions called by primary results
  max_called_functions: 12     # Increased called functions for better context
  called_function_depth: 2      # Depth of function call chain to follow  
  max_total_context_chunks: 15    # Increased total chunks for comprehensive context

ai:
  model: "gemini-2.5-flash-lite"
  max_tokens: 8000
  temperature: 0.1
  thinking_budget: 0

storage:
  db_path: "data/centipede.db"
  index_path: "data/index"

logging:
  level: "info"
  format: "text"
  file: ""
```

### Configuration Priority Examples

```bash
# If you have in config.yaml:
ai:
  thinking_budget: 5

# But set environment variable:
export CENTIPEDE_AI_THINKING_BUDGET=0

# The environment variable (0) will be used, not the config file value (5)
```

## Supported Languages

- **Go**: Native support using Go's `go/ast` package for precise parsing
- **Python**: Tree-sitter based parsing using `go-tree-sitter` library

Additional languages can be added by implementing the parser interface in `internal/crawler/`.

## How It Works

1. **Indexing**: Centipede crawls your project directory and extracts functions using language-specific parsers with rich metadata extraction
2. **Storage**: Code chunks with enhanced metadata are stored in SQLite and indexed using Bleve for fast search
3. **Incremental Updates**: Only changed files are reprocessed, with automatic cleanup of deleted files
4. **Modular Search**: The unified search package (`internal/search/`) provides consistent multi-strategy search across both `search` and `ask` commands using:
   - **Strategy Coordination**: Orchestrator pattern coordinates phrase, term, fuzzy, and semantic search strategies
   - **Advanced Scoring**: Multi-factor weighted scoring with transparent reasoning and score normalization
   - **Result Merging**: Intelligent deduplication and merging of results from multiple strategies
   - **Context Enhancement**: Function relationship analysis and called function discovery for comprehensive context
5. **AI Context**: Enhanced search results provide rich context to Gemini 2.5 Flash for accurate explanations

The modular search architecture ensures both `search` and `ask` commands deliver consistent, high-quality results through a unified interface. For detailed information about search configuration and optimization, see [docs/SEARCH.md](docs/SEARCH.md).

## Performance Optimizations

- **Modular Search Architecture**: Orchestrated multi-strategy search with consistent behavior across commands
- **Advanced Search Intelligence**: Multi-factor weighted scoring with configurable parameters for optimal relevance
- **Unified Interface**: Both `search` and `ask` commands use the same modular search package for consistency
- **Thinking Mode Disabled**: By default, Gemini's thinking mode is disabled (`thinking_budget: 0`) for 3x faster responses
- **Incremental Indexing**: File hash tracking ensures only changed files are reprocessed
- **Concurrent Processing**: Multi-worker architecture for faster indexing of large codebases

## Advanced Search Configuration

Centipede features a sophisticated modular search system with 25+ configurable parameters. The unified search package (`internal/search/`) provides consistent behavior across both `search` and `ask` commands. For detailed information about customizing search behavior, scoring weights, and performance tuning, see [docs/SEARCH.md](docs/SEARCH.md).

Key search capabilities:
- **Modular Architecture**: Orchestrated strategy pattern with phrase, term, fuzzy, and semantic search modules
- **Unified Interface**: Both `search` and `ask` commands use `search.PerformIntelligentSearch()` and `search.PerformAskSearch()` 
- **Multi-Strategy Search**: Coordinated phrase search, term search, and fuzzy search with intelligent merging
- **Advanced Scoring**: Multi-factor weighted scoring with transparent reasoning and 0.0-1.0 normalization
- **Context Enhancement**: Function relationship analysis and called function discovery for comprehensive context
- **Configurable Thresholds**: Fine-tune search sensitivity and result quality via environment variables or YAML

Quick search configuration examples:
```bash
# Increase result limit for broader searches
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=10

# Lower threshold for more results
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.1

# Adjust search strategy thresholds
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.1
```

## Troubleshooting

### Common Issues

**"failed to load configuration: AI API key is required"**
- Ensure `GEMINI_API_KEY` is set in your `.env` file
- Verify the `.env` file is in the same directory as the executable

**"no results found" when searching**
- Run `./build/centipede index .` to index your codebase first
- Check that your files are in supported languages (Go, Python)
- Verify files aren't excluded by patterns in `config.yaml`

**Slow AI responses**
- Ensure `thinking_budget: 0` in your configuration for fastest responses
- Check your internet connection to Google's API servers

### Debug Logging

Enable debug logging to troubleshoot issues:

```bash
# Via environment variable
export CENTIPEDE_LOGGING_LEVEL=debug
./build/centipede index .

# Or in config.yaml
logging:
  level: "debug"
```

## Development

### Building from Source

```bash
# Install dependencies
make deps

# Run tests
make test

# Build binary
make build

# Run in development mode
make dev

# Clean build artifacts
make clean
```

### Project Structure

```
centipede/
├── cmd/                    # CLI application entry point
├── internal/               # Private application code
│   ├── search/             # Modular search package (NEW ARCHITECTURE)
│   │   ├── types.go        # Search interfaces and result types
│   │   ├── orchestrator.go # Strategy coordination and merging
│   │   ├── scoring.go      # Advanced scoring algorithms
│   │   ├── phrase.go       # Phrase search strategy
│   │   ├── term.go         # Term search strategy  
│   │   ├── fuzzy.go        # Fuzzy search strategy
│   │   └── semantic.go     # Semantic search strategy
│   ├── ai/                 # Gemini API integration
│   ├── config/             # Configuration management
│   ├── crawler/            # File parsing and extraction
│   ├── engine/             # Core indexing orchestration
│   ├── indexer/            # Bleve search engine integration
│   └── storage/            # SQLite database layer
├── pkg/types/              # Enhanced data models
│   └── chunk.go            # Rich CodeChunk structure with metadata
├── docs/                   # Documentation
│   ├── DEVELOPMENT.md      # Development guide and architecture
│   ├── STATUS.md           # Project status and accomplishments
│   └── SEARCH.md           # Advanced search configuration guide
├── data/                   # Database and index files (created at runtime)
├── config.yaml             # Project configuration
├── .env.example            # Environment variable template
└── .env                    # Your local environment (not committed)
```

### Adding Language Support

To add support for a new programming language:

1. Implement the `Parser` interface in `internal/crawler/`
2. Update `GetParser()` function to handle the new language
3. Add language to supported list in `internal/config/defaults.go`
4. Add file extensions to `LanguageExtensions()` mapping
5. Add tests for the new parser

## Security Considerations

- **API Key Management**: API keys are only stored in local `.env` files, never in committed code
- **Local Storage**: All indexed data stays local in SQLite database
- **No Data Transmission**: Only search queries and context are sent to Gemini API, not your entire codebase
- **Rate Limiting**: Built-in respect for API rate limits

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Bleve](https://github.com/blevesearch/bleve) for search indexing
- Uses [Tree-sitter](https://tree-sitter.github.io/) for Python parsing
- Powered by [Google's Gemini API](https://ai.google.dev/) for AI explanations
- CLI built with [Cobra](https://github.com/spf13/cobra)

---

**Important**: Centipede is designed for code explanation and guidance, not code generation. It helps you understand and navigate your existing codebase more effectively through intelligent search and AI-powered explanations.