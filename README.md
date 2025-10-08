# Centipede

**Intelligent Code Indexing and Search with AI-Powered Analysis**

Centipede is a Go-based code understanding tool that helps you navigate and comprehend your codebase through intelligent search and AI-powered explanations. It indexes your code at both function and file levels, enabling fast search and contextual AI responses about your code.

## What is Centipede?

Centipede solves a common problem for developers: **understanding large or unfamiliar codebases**. Instead of manually searching through files or relying on basic grep, Centipede:

- **Indexes your entire codebase** with function-level and file-level context
- **Finds code instantly** using intelligent multi-strategy search
- **Explains code with AI** using Google's Gemini to answer questions about your code
- **Updates incrementally** by only re-indexing changed files

### Key Features

- 🚀 **Fast Search**: Multi-strategy search (phrase, term, fuzzy, semantic) with relevance scoring
- 🤖 **AI-Powered Q&A**: Ask natural language questions about your codebase
- 📊 **Dual-Chunk Indexing**: Indexes both functions (CodeChunk) and files (ContextChunk) for complete understanding
- ⚡ **Incremental Updates**: Only re-indexes modified files using SHA-256 change detection
- 🌍 **Multi-Language**: Native support for Go and Python, with fallback for any file type
- 🔧 **Highly Configurable**: 50+ parameters to tune search behavior and AI responses

## Quick Start

### Prerequisites

- Go 1.25 or later
- Gemini API key from [Google AI Studio](https://aistudio.google.com/)

### Installation

```bash
# Clone the repository
git clone https://github.com/elxgy/centipede.git
cd centipede

# Build the application
make build

# Create environment file and add your API key
cp .env.example .env
# Edit .env and set: GEMINI_API_KEY=your_actual_api_key_here
```

### Basic Usage

```bash
# Index your codebase (run once, then only when files change)
./build/centipede index .

# Search for code
./build/centipede search "authentication function"

# Search with file context
./build/centipede search "error handling" --with-context

# Ask AI about your code
./build/centipede ask "How does the user login work?"
./build/centipede ask "What is the entry point of this application?"
```

## How It Works

### 1. Indexing Phase

Centipede crawls your codebase and creates two types of indexed chunks:

- **CodeChunk**: Individual functions with metadata (signature, complexity, called functions)
- **ContextChunk**: File-level context (imports, globals, comments)

```
Your Code → Parser → CodeChunks + ContextChunks → SQLite + Bleve Index
```

**Incremental indexing** means subsequent runs only process changed files (detected via SHA-256 hashing), making updates lightning fast.

### 2. Search Phase

When you search, Centipede uses multiple strategies:

1. **Phrase Search**: Exact phrase matching
2. **Term Search**: Individual keyword matching
3. **Fuzzy Search**: Approximate matching (activated if needed)
4. **Semantic Search**: Concept expansion for AI queries
5. **Architectural Search**: Entry point detection for overview questions

Results are scored and ranked by relevance (0.0-1.0), then enriched with file context automatically.

### 3. AI Analysis Phase

For the `ask` command:

1. Searches for relevant code using AI-optimized parameters
2. Expands query semantically if needed (e.g., "auth" → "login", "authentication", "token")
3. Gathers comprehensive context (functions + file-level code)
4. Sends context to Gemini with your question
5. Returns AI-generated explanation

## Commands

| Command | Description | Example |
|---------|-------------|---------|
| `index [path]` | Index a directory | `./build/centipede index .` |
| `search <query>` | Search for code | `./build/centipede search "CreateHandler"` |
| `search <query> --with-context` | Search with file context | `./build/centipede search "auth" --with-context` |
| `ask <question>` | Ask AI about code | `./build/centipede ask "How does indexing work?"` |

## Configuration

Centipede uses hierarchical configuration:

1. **Environment variables** (highest priority) - Use `CENTIPEDE_` prefix
2. **config.yaml** - Project configuration file
3. **Built-in validation** - Minimal required defaults

### Essential Configuration

**API Key** (required in `.env` file):
```bash
GEMINI_API_KEY=your_actual_api_key_here
```

**Basic config.yaml**:
```yaml
project:
  root_path: "."
  exclude_patterns:
    - "vendor/**"
    - "node_modules/**"
    - ".git/**"

indexing:
  languages:
    - go
    - python
  workers: 4

ai:
  model: "gemini-2.5-flash-lite"
  temperature: 0.0
  thinking_budget: 0  # Disabled for 3x faster responses
```

### Quick Configuration Examples

**Faster AI responses**:
```bash
export CENTIPEDE_AI_THINKING_BUDGET=0
export CENTIPEDE_AI_MAX_TOKENS=1500
```

**More search results**:
```bash
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=15
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2
```

**Broader AI context**:
```bash
export CENTIPEDE_ASK_MAX_RESULTS=60
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=20
```

For comprehensive configuration documentation including search strategies, scoring weights, and advanced tuning, see **[docs/SEARCH.md](docs/SEARCH.md)**.

## Supported Languages

| Language | Parser | Features |
|----------|--------|----------|
| **Go** | Native AST | Functions, methods, signatures, complexity, doc comments |
| **Python** | Tree-sitter | Functions, methods, classes, docstrings, decorators |
| **Others** | General | Full file indexed as searchable context |

The GeneralParser ensures **100% codebase coverage** - even files without specialized parsers are indexed and searchable.

## Architecture Overview

```
┌─────────────────────────────────────────────────┐
│                   CLI Layer                      │
│    (index / search / ask commands)              │
└────────────┬────────────────────────────────────┘
             │
             ▼
┌─────────────────────────────────────────────────┐
│              Application Layer                   │
│   (SearchService / IndexService / AI Service)   │
└────────────┬────────────────────────────────────┘
             │
      ┌──────┴──────┐
      │             │
      ▼             ▼
┌──────────┐  ┌──────────────┐
│  Search  │  │    Index     │
│  Engine  │  │    Engine    │
│          │  │              │
│ • Phrase │  │ • Crawler    │
│ • Term   │  │ • Parsers    │
│ • Fuzzy  │  │ • Hash Check │
│ • Score  │  │ • Incremental│
└────┬─────┘  └──────
┬───────┘
     │               │
     └───────┬───────┘
             ▼
┌─────────────────────────────────────────────────┐
│            Storage Layer                         │
│  SQLite (data) + Bleve (full-text index)       │
│  • CodeChunks (functions)                       │
│  • ContextChunks (files)                        │
│  • FileMetadata (change tracking)               │
└─────────────────────────────────────────────────┘
```

For detailed architecture documentation, see **[docs/PROJECT.MD](docs/PROJECT.MD)**.

## Performance

**Typical Performance**:
- Initial indexing: 30-120 seconds for 10,000 files
- Incremental indexing: 2-10 seconds for typical changes
- Search query: 50-150ms
- AI response: 1-3 seconds (with thinking_budget=0)

**Memory Usage**:
- Baseline: ~50MB
- Per 10,000 indexed functions: ~1MB

## Troubleshooting

### Common Issues

**"AI API key is required"**
- Ensure `GEMINI_API_KEY` is set in your `.env` file
- Verify `.env` is in the same directory as the executable

**"No results found"**
- Run `./build/centipede index .` first to index your code
- Check files aren't excluded by patterns in config.yaml
- Try lowering `min_score_threshold` for broader results

**Slow AI responses**
- Ensure `thinking_budget: 0` in config for fastest responses
- Reduce `max_tokens` to 1500 or lower
- Check internet connection

**Indexing is slow**
- Increase `workers` in config (default: 4)
- Add more patterns to `exclude_patterns`
- Check `max_file_size` limit (default: 1MB)

### Debug Logging

```bash
export CENTIPEDE_LOGGING_LEVEL=debug
./build/centipede index .
```

## Development

```bash
# Install dependencies
make deps

# Build
make build

# Run tests
make test

# Clean build artifacts
make clean
```

See **[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)** for complete development guide.

## Project Structure

```
centipede/
├── cmd/                    # CLI application entry point
├── internal/               # Internal packages
│   ├── search/            # Multi-strategy search engine
│   ├── ask/               # AI-powered Q&A
│   ├── ai/                # Gemini API integration
│   ├── crawler/           # Multi-language parsing
│   ├── engine/            # Incremental indexing
│   ├── indexer/           # Bleve full-text search
│   ├── storage/           # SQLite persistence
│   └── config/            # Configuration management
├── pkg/types/             # Public data models
├── docs/                  # Documentation
│   ├── PROJECT.MD         # Architecture & technical details
│   ├── STATUS.md          # Project status & roadmap
│   ├── SEARCH.md          # Advanced search configuration
│   └── DEVELOPMENT.md     # Development guide
├── config.yaml            # Configuration file
├── .env.example           # Environment template
└── README.md              # This file
```

## Documentation

- **[docs/PROJECT.MD](docs/PROJECT.MD)** - Detailed architecture and technical specifications
- **[docs/SEARCH.md](docs/SEARCH.md)** - Advanced search configuration and tuning
- **[docs/STATUS.md](docs/STATUS.md)** - Project status, features, and roadmap
- **[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)** - Development setup and guidelines

## Security

- **API Keys**: Stored only in local `.env` files, never committed
- **Local Storage**: All indexed data stays in local SQLite database
- **Limited Data Transmission**: Only search context sent to Gemini, not entire codebase
- **Configurable Exclusions**: Exclude sensitive files via `exclude_patterns`

## Dependencies

- [google.golang.org/genai](https://pkg.go.dev/google.golang.org/genai) - Official Google AI SDK
- [github.com/blevesearch/bleve](https://github.com/blevesearch/bleve) - Full-text search engine
- [github.com/jmoiron/sqlx](https://github.com/jmoiron/sqlx) - SQL toolkit
- [github.com/spf13/cobra](https://github.com/spf13/cobra) - CLI framework
- [github.com/spf13/viper](https://github.com/spf13/viper) - Configuration management
- [github.com/smacker/go-tree-sitter](https://github.com/smacker/go-tree-sitter) - Python parsing

## Contributing

Contributions are welcome! Please read [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) for development guidelines.

## Roadmap

- [ ] Additional language support (JavaScript, TypeScript, Rust, Java)
- [ ] Vector embeddings for semantic code search
- [ ] Web UI for code browsing
- [ ] IDE plugins (VSCode, IntelliJ)
- [ ] Git integration with commit hooks
- [ ] Custom query language

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

Built with excellent open-source tools:
- [Bleve](https://github.com/blevesearch/bleve) for blazing-fast search
- [Tree-sitter](https://tree-sitter.github.io/) for robust parsing
- [Google Gemini](https://ai.google.dev/) for intelligent code analysis
- [Cobra](https://github.com/spf13/cobra) & [Viper](https://github.com/spf13/viper) for CLI & configuration

---

**Centipede helps you understand code, not generate it.** It's designed for code comprehension, navigation, and explanation through intelligent search and AI-powered analysis.