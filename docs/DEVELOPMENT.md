# Development Guide

## Getting Started

1. **Setup Development Environment**
   ```bash
   make setup
   make init-project
   ```
   This will install necessary Go tools and dependencies.

2. **Create Environment File**
   Create a `.env` file in the root of the project and add your Gemini API key. You can also set `CENTIPEDE_AI_API_KEY` as an alternative.
   ```bash
   # .env
   GEMINI_API_KEY="your-actual-api-key-here"
   # OR alternatively:
   # CENTIPEDE_AI_API_KEY="your-actual-api-key-here"
   ```

3. **Build and Run**
   ```bash
   # Build the binary
   make build

   # Index the current codebase (with incremental updates)
   ./build/centipede index .

   # Run a search query
   ./build/centipede search "CreateBleveIndexer"

   # Ask an AI-powered question about the code
   ./build/centipede ask "How does the dual-chunk indexing work?"
   ```

## Architecture Overview

The project follows a clean, modular architecture with clear separation of concerns and a revolutionary dual-chunk indexing system:

```
internal/search/      # Modular search package (unified interface)
├── types.go         # Search interfaces and types
├── orchestrator.go  # Strategy coordination & context enrichment
├── scoring.go       # Scoring algorithms and merging
├── phrase.go        # Exact phrase search strategy
├── term.go          # Term-based search strategy
├── fuzzy.go         # Fuzzy matching strategy
└── semantic.go      # Semantic search strategy

cmd/                 # Command-line interface
├── search.go        # Uses search.PerformIntelligentSearch()
├── ask.go           # Uses search.PerformAskSearch() 
├── index.go         # Indexing operations
└── main.go          # Entry point

internal/
├── ai/              # AI integration (Gemini)
├── config/          # Configuration management (NO defaults.go - YAML only)
├── crawler/         # Dual-chunk, multi-language parsing
│   ├── golang.go    # Go AST parser (functions + file context)
│   ├── python.go    # Tree-sitter parser (functions + file context)
│   └── general.go   # General parser (entire file as ContextChunk)
├── engine/          # Core engine coordination
├── indexer/         # Dual-chunk search indexing (Bleve)
└── storage/         # Data persistence (SQLite)

pkg/types/           # Core data models
└── chunk.go         # Chunk interface, CodeChunk, and ContextChunk
```

### Core Components

1. **Crawler** (`internal/crawler/`) **DUAL-CHUNK INDEXING ARCHITECTURE**
   - File discovery and filtering based on config.
   - Language-specific parsers (Go AST, Tree-sitter for Python) that extract two types of chunks:
     - **`CodeChunk`**: Individual functions/methods with rich metadata (signatures, dependencies, complexity, called functions, etc.).
     - **`ContextChunk`**: File-level context (imports, globals, comments, non-function declarations).
   - A **`GeneralParser`** fallback that treats any unsupported file type as a single `ContextChunk`, ensuring 100% of the codebase is searchable.
   - Hash-based incremental processing - only changed files are reprocessed.

2. **Storage** (`internal/storage/`)
   - SQLite database layer using `sqlx`.
   - Persistence for `FileMetadata`, `CodeChunk`, and `ContextChunk` in separate tables.
   - Handles incremental indexing logic by storing file hashes.
   - Automatic cleanup of deleted files and stale chunks.

3. **Indexer** (`internal/indexer/`)
   - Bleve search engine integration with dual-chunk support.
   - Full-text indexing of both CodeChunk and ContextChunk types.
   - Chunks are tagged with their type (`function` or `context`) in the index.
   - Configurable analyzers for different field types (content, function names, language).

4. **Search** (`internal/search/`) **MODULAR SEARCH ARCHITECTURE**
   - **orchestrator.go**: High-level search coordination with automatic context enrichment.
   - **types.go**: Defines unified search interfaces and result structures.
   - **scoring.go**: Advanced multi-factor scoring algorithms with 0.0-1.0 normalization.
   - **phrase.go**, **term.go**, **fuzzy.go**, **semantic.go**: Individual search strategy modules.
   - Both `search` and `ask` commands use the same unified search package for consistency.

5. **AI** (`internal/ai/`)
   - Gemini 2.5 Flash API integration.
   - The `ask` command builds rich prompts with both CodeChunks and ContextChunks.
   - Optimized for speed with thinking budget disabled by default.

6. **Configuration** (`internal/config/`)
   - **SIMPLIFIED**: No more defaults.go - all configuration via config.yaml and environment variables.
   - Hierarchical precedence: Environment Variables → config.yaml → minimal validation.
   - Separate SearchConfig and AskConfig for command-specific optimization.
   - Rich configuration for dual-chunk indexing, scoring weights, and search strategies.

7. **CLI** (`cmd/`)
   - Cobra-based command-line interface.
   - `ask` command now formats the enriched context (code + file context) for the AI prompt.

### Data Flow

**Dual-Chunk Indexing:**
`Source Code → Language-Specific Parser → (CodeChunks + ContextChunks) → Storage (SQLite) → Indexer (Bleve)`

**Unified Search (both search and ask commands):**
`User Query → CLI → Modular Search Package → (Multi-Strategy Search + Context Enrichment) → Storage (SQLite) → Results`

**AI-Enhanced Context (ask command):**
`Search Results → Context Enhancement → Rich Prompt → AI (Gemini 2.5 Flash) → Context-Aware Answer`

## Adding a New Language

1. **Implement `Parser` interface** in a new file in `internal/crawler/`. Your parser should produce both `CodeChunk`s for functions and a `ContextChunk` for file-level context.
2. **Update `GetParser`** in `internal/crawler/parser.go` to add the new language case.
3. **Add to configuration** in `config.yaml` under `indexing.languages`.
4. If you don't provide a specific parser, the **`GeneralParser`** will automatically handle the file, making its entire content searchable as a `ContextChunk`.

## Configuration System

Since the removal of `defaults.go`, Centipede uses a simplified configuration approach:

### Hierarchy (highest to lowest precedence):
1. **Environment Variables** (prefix: `CENTIPEDE_`)
2. **config.yaml** (project-wide settings)  
3. **Built-in validation** (minimal fallbacks)

### Key Configuration Sections:

**Dual-Chunk Indexing:**
```yaml
indexing:
  languages: [go, python]
  mapping:
    default_analyzer: "en"
    content_field_analyzer: "en"
    func_name_field_analyzer: "keyword"
    # ... other Bleve analyzer settings
```

**Search vs Ask Optimization:**
- `search:` - Precision-focused configuration for direct search
- `ask:` - AI-optimized configuration for broader context gathering

**Advanced Features:**
- Semantic expansion for ask command
- Architectural search patterns
- Multi-factor scoring with configurable weights
- Context enhancement with called function discovery

(... remaining content of the file is unchanged ...)