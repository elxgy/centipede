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
   ./build/centipede ask "How does the incremental indexing work?"
   ```

## Architecture Overview

The project follows a clean, modular architecture with clear separation of concerns:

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
├── config/          # Configuration management
├── crawler/         # Dual-context, multi-language parsing
├── engine/          # Core engine coordination
├── indexer/         # Search indexing (Bleve)
└── storage/         # Data persistence (SQLite)

pkg/types/           # Core data models (Chunk interface)
└── chunk.go         # CodeChunk, ContextChunk, and Chunk interface
```

### Core Components

1. **Crawler** (`internal/crawler/`) **DUAL-INDEXING**
   - File discovery and filtering based on config.
   - Language-specific parsers (Go AST, Tree-sitter for Python) that extract two types of chunks:
     - **`CodeChunk`**: For individual functions, with rich metadata (signatures, etc.).
     - **`ContextChunk`**: For file-level context (imports, globals, comments).
   - A **`GeneralParser`** fallback that treats any unsupported file type as a single `ContextChunk`, ensuring 100% of the codebase is searchable.

2. **Storage** (`internal/storage/`)
   - SQLite database layer using `sqlx`.
   - Persistence for `FileMetadata`, `CodeChunk`, and the new **`ContextChunk`** in separate tables.
   - Handles incremental indexing logic by storing file hashes.

3. **Indexer** (`internal/indexer/`)
   - Bleve search engine integration.
   - Full-text indexing of all chunk types.
   - Chunks are tagged with their type (`function` or `context`) in the index, allowing for type-specific queries.

4. **Search** (`internal/search/`) **CONTEXT-AWARE ARCHITECTURE**
   - **orchestrator.go**: High-level search coordination. After finding the most relevant chunks, it performs **Automatic Context Enrichment**: for every `CodeChunk` in the results, it automatically fetches the corresponding `ContextChunk` from the same file and attaches it to the search result.
   - **types.go**: Defines the `SearchResult` struct which now contains the primary `Chunk` that matched and an `AttachedContext` field to hold the file-level context.
   - **scoring.go**: Advanced multi-factor scoring algorithms. Primarily scores `CodeChunk`s based on function name, content, etc.

5. **AI** (`internal/ai/`)
   - Gemini API integration.
   - The `ask` command now builds a much richer prompt for the AI, including both the specific functions (`CodeChunk`s) and the file-level context (`ContextChunk`s) associated with them.

6. **Configuration** (`internal/config/`)
   - Centralized configuration management with Viper.

7. **CLI** (`cmd/`)
   - Cobra-based command-line interface.
   - `ask` command now formats the enriched context (code + file context) for the AI prompt.

### Data Flow

**Indexing (Dual-Chunk):**
`Source Code → Crawler → (CodeChunks + ContextChunks) → Storage (SQLite) → Indexer (Bleve)`

**Asking (Context-Enriched):**
`User Question → CLI (ask) → Search Orchestrator → (Multi-Strategy Search + Context Enrichment) → Storage (SQLite) → AI (Gemini) → Context-Aware Answer`

## Adding a New Language

1. **Implement `Parser` interface** in a new file in `internal/crawler/`. Your parser should produce both `CodeChunk`s for functions and a `ContextChunk` for the file.
2. **Update `GetParser`** in `internal/crawler/parser.go` to add the new language case.
3. If you don't provide a specific parser, the **`GeneralParser`** will automatically handle the file, making its entire content searchable.

(... remaining content of the file is unchanged ...)