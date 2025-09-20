# Centipede

Centipede is a Go-based intelligent code indexing and search tool that leverages Google's Gemini 2.5 Flash API to provide contextual, AI-powered explanations and guidance about your codebase. It performs function-level indexing with incremental updates and provides fast, context-aware search capabilities.

## Features

- **Advanced Intelligent Search**: Multi-strategy search with professional-grade scoring (0.0-1.0 normalization)
- **Configurable Search Engine**: 25+ tunable parameters for optimal relevance and performance
- **AI-Powered Explanations**: Get contextual explanations using Gemini 2.5 Flash with optimized performance
- **Function-Level Indexing**: Parse and index code at the function level for precise results
- **Incremental Updates**: Only reindex changed files for efficiency, with automatic cleanup of deleted files
- **Multi-Language Support**: Currently supports Go (native AST) and Python (Tree-sitter)
- **Fast Search**: Built on Bleve search engine for sub-second results with intelligent scoring
- **Context-Aware**: Provides relevant code context for better AI responses
- **Flexible Configuration**: Multiple configuration sources with clear precedence hierarchy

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

```bash
# Optional: Override any config setting with CENTIPEDE_ prefix
CENTIPEDE_AI_THINKING_BUDGET=0
CENTIPEDE_LOGGING_LEVEL=debug
CENTIPEDE_INDEXING_WORKERS=8
# Advanced search configuration (see docs/SEARCH.md for full list)
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=5
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.1
```
```

### Configuration File (config.yaml)

The `config.yaml` file contains project-wide settings that can be committed to version control. **Never put API keys in this file.**

```yaml
# Project settings
project:
  root_path: "."
  exclude_patterns:
    - "vendor/*"
    - ".git/*"
    - "__pycache__/*"
    - "node_modules/*"

# Indexing settings
indexing:
  languages:
    - go
    - python
  batch_size: 100
  workers: 4
  max_file_size: 1048576  # 1MB

# Search settings
search:
  max_results: 15
  similarity_threshold: 0.8
  context_window: 10
  # Advanced Search Intelligence (see docs/SEARCH.md for details)
  max_final_results: 3           # Maximum final results to return
  min_score_threshold: 0.2       # Minimum score to include results
  phrase_search_threshold: 0.3   # Threshold for exact phrase matches
  term_search_threshold: 0.15    # Threshold for individual term matches
  fuzzy_search_threshold: 0.05   # Threshold for fuzzy/partial matches
  term_min_length: 3             # Minimum length for search terms
  min_results_for_fuzzy: 5       # Minimum results before enabling fuzzy search

# AI settings (no API key here!)
ai:
  model: "gemini-2.5-flash"
  max_tokens: 32000
  temperature: 0.1
  thinking_budget: 0  # 0=disabled, >0=enabled for thinking

# Storage settings
storage:
  db_path: "./data/centipede.db"
  index_path: "./data/index"

# Logging settings
logging:
  level: "info"
  format: "text"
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

1. **Indexing**: Centipede crawls your project directory and extracts functions using language-specific parsers
2. **Storage**: Code chunks are stored in SQLite with metadata and indexed using Bleve for fast search
3. **Incremental Updates**: Only changed files are reprocessed, with automatic cleanup of deleted files
4. **Intelligent Search**: Multi-strategy search with weighted scoring provides relevant code chunks for queries
5. **AI Context**: Search results are used to provide context to Gemini 2.5 Flash for accurate explanations

The search system uses sophisticated algorithms to ensure high-quality results. For detailed information about search configuration and optimization, see [docs/SEARCH.md](docs/SEARCH.md).

## Performance Optimizations

- **Advanced Search Intelligence**: Multi-factor weighted scoring with configurable parameters for optimal relevance
- **Thinking Mode Disabled**: By default, Gemini's thinking mode is disabled (`thinking_budget: 0`) for 3x faster responses
- **Focused Results**: Returns 1-5 highly relevant results instead of overwhelming output (9-10+ results)
- **Incremental Indexing**: File hash tracking ensures only changed files are reprocessed
- **Concurrent Processing**: Multi-worker architecture for faster indexing of large codebases
- **Memory Efficient**: Streaming file processing handles large repositories without excessive memory usage

## Advanced Search Configuration

Centipede features a sophisticated search system with 25+ configurable parameters. For detailed information about customizing search behavior, scoring weights, and performance tuning, see [docs/SEARCH.md](docs/SEARCH.md).

Key search capabilities:
- **Multi-Strategy Search**: Phrase search, term search, and fuzzy search with intelligent merging
- **Weighted Scoring**: Function name matching (40%), phrase matching (25%), query coverage (20%), exact words (10%), term frequency (5%)
- **Score Normalization**: All results normalized to 0.0-1.0 range with transparent reasoning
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
├── cmd/centipede/          # CLI application entry point
├── internal/               # Private application code
│   ├── ai/                 # Gemini API integration
│   ├── config/             # Configuration management
│   ├── crawler/            # File parsing and extraction
│   ├── engine/             # Core indexing orchestration
│   ├── indexer/            # Bleve search engine integration
│   └── storage/            # SQLite database layer
├── pkg/types/              # Public type definitions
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

## Contributing

We welcome contributions! Please follow these steps:

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Make your changes and add tests
4. Ensure tests pass: `make test`
5. Ensure code builds: `make build`
6. Update documentation if needed
7. Commit your changes: `git commit -am 'Add feature'`
8. Push to the branch: `git push origin feature-name`
9. Submit a pull request

### Development Guidelines

- Follow Go best practices and `gofmt` formatting
- Add tests for new functionality
- Update documentation for user-facing changes
- Ensure configuration changes are reflected in both `config.yaml` and `.env.example`

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [Bleve](https://github.com/blevesearch/bleve) for search indexing
- Uses [Tree-sitter](https://tree-sitter.github.io/) for Python parsing
- Powered by [Google's Gemini API](https://ai.google.dev/) for AI explanations
- CLI built with [Cobra](https://github.com/spf13/cobra)

---

**Important**: Centipede is designed for code explanation and guidance, not code generation. It helps you understand and navigate your existing codebase more effectively through intelligent search and AI-powered explanations.