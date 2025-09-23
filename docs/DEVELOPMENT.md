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
├── orchestrator.go  # Strategy coordination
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
├── crawler/         # Multi-language parsing
├── engine/          # Core engine coordination
├── indexer/         # Search indexing (Bleve)
└── storage/         # Data persistence (SQLite)

pkg/types/           # Enhanced data models
└── chunk.go         # Rich CodeChunk structure
```

The modular search package provides a unified interface for both `search` and `ask` commands, ensuring consistent behavior and maintainability.

### Core Components

1. **Crawler** (`internal/crawler/`)
   - File discovery and filtering based on config.
   - Language-specific parsers (Go AST, Tree-sitter for Python).
   - Extracts functions into `CodeChunk` objects with rich metadata.
   - Supports signatures, dependencies, complexity analysis, and semantic tagging.

2. **Storage** (`internal/storage/`)
   - SQLite database layer using `sqlx`.
   - Persistence for `CodeChunk` and `FileMetadata`.
   - Handles incremental indexing logic by storing file hashes.
   - Enhanced schema supporting rich metadata fields.

3. **Indexer** (`internal/indexer/`)
   - Bleve search engine integration.
   - Full-text indexing of `CodeChunk` content.
   - Provides search capabilities with custom mapping.

4. **Search** (`internal/search/`) **NEW MODULAR ARCHITECTURE**
   - **types.go**: Search interfaces, result types, and scoring configurations
   - **scoring.go**: Advanced multi-factor scoring algorithms with transparent reasoning
   - **phrase.go**: Phrase search strategy for exact matches
   - **term.go**: Term search strategy for individual keywords  
   - **fuzzy.go**: Fuzzy search strategy for partial matches
   - **semantic.go**: Semantic query generation and architectural search patterns
   - **orchestrator.go**: High-level search coordination and result merging

5. **AI** (`internal/ai/`)
   - Gemini API integration using official googleapis/go-genai v1.25.0.
   - Optimized thinking mode configuration for performance.
   - Context-aware code explanation generation using modular search.

6. **Configuration** (`internal/config/`)
   - Centralized configuration management with Viper.
   - YAML config files with environment variable overrides.
   - Proper precedence order for configuration sources.
   - 25+ configurable search parameters.

7. **CLI** (`cmd/`)
   - Cobra-based command-line interface with simplified structure.
   - `index` command for indexing with incremental updates.
   - `search` command for querying using modular search package.
   - `ask` command for AI-powered explanations using modular search package.
   - `common.go` for shared service initialization.

### Data Flow

**Indexing:**
`Source Code → Crawler → Storage (SQLite) → Indexer (Bleve)`

**Searching (search command):**
`User Query → CLI (search) → Search Package (orchestrator.go) → Multi-Strategy Search → Indexer (Bleve) → Storage (SQLite) → Results`

**Asking (ask command):**
`User Question → CLI (ask) → Search Package (orchestrator.go) → Multi-Strategy Search → Indexer (Bleve) → Storage (SQLite) → AI (Gemini 2.5 Flash) → Context-Aware Answer`

## Current Implementation Status

### ✅ All Phases Complete

#### Phase 1: Core Infrastructure ✅ COMPLETE
- [x] Project structure with proper Go module organization
- [x] Configuration system using Viper with YAML and environment support
- [x] Data models in `pkg/types` with comprehensive type definitions
- [x] CLI framework using Cobra with all commands implemented

#### Phase 2: File Processing & Incremental Indexing ✅ COMPLETE
- [x] Go AST parser for native Go function extraction
- [x] Python Tree-sitter parser using go-tree-sitter
- [x] File crawler with glob matching and configurable exclusion patterns
- [x] File hash and modification time tracking for incremental indexing
- [x] Deleted file cleanup to maintain index integrity

#### Phase 3: Storage & Search ✅ COMPLETE
- [x] SQLite schema for chunks and metadata with proper relationships
- [x] Bleve integration for high-performance full-text search
- [x] `index` command with incremental updates and performance optimization
- [x] `search` command with filtering and ranking capabilities

#### Phase 4: AI Integration ✅ COMPLETE
- [x] `ask` command for context-aware code explanations
- [x] Gemini client using latest googleapis/go-genai v1.25.0 SDK
- [x] Context preparation from search results with relevance ranking
- [x] Response processing with proper error handling
- [x] Thinking mode optimization for 3x faster responses

#### Phase 5: Production Optimization ✅ COMPLETE
- [x] SDK migration to official Google library for future-proof architecture
- [x] Configuration centralization with proper precedence
- [x] Performance optimizations (thinking mode disabled by default)
- [x] Comprehensive error handling and validation
- [x] Documentation updates reflecting current implementation

#### Phase 7: Advanced Search Intelligence ✅ COMPLETE
- [x] Intelligent multi-factor scoring system with weighted components
- [x] Score normalization to professional 0.0-1.0 range with 1.0 maximum
- [x] Configuration management system with 25+ tunable parameters
- [x] Elimination of all hardcoded values via centralized config
- [x] Function optimization removing redundant Search/SearchWithLimit methods
- [x] Multi-strategy search with phrase, term, and fuzzy approaches
- [x] Detailed match reasoning and scoring transparency
- [x] Result quality improvement from 9-10 to 1-5 focused chunks

#### Phase 8: Documentation Updates ✅ COMPLETE
- [x] STATUS.md updated reflecting advanced search system improvements
- [x] DEVELOPMENT.md enhanced with current architecture and all phases
- [x] Configuration documentation covering 25+ new parameters
- [x] Search system architecture documentation with scoring explanations

#### Phase 10: Modular Search Architecture ✅ COMPLETE
- [x] Complete `internal/search/` package with 7 specialized modules
- [x] Unified search interfaces used by both `ask` and `search` commands  
- [x] Orchestrator pattern for high-level search coordination
- [x] Enhanced data models with rich metadata support
- [x] Clean separation of concerns and proper abstractions
- [x] Single source of truth for search algorithms

### Advanced AI Search Strategy

The `ask` command uses the modular search package (`internal/search/`) with a sophisticated multi-strategy approach coordinated by the orchestrator:

**Strategy 1: Intelligent Search Orchestration**
- Uses `search.PerformAskSearch()` from the modular search package
- Coordinates multiple search strategies through the orchestrator pattern
- Provides consistent, unified search behavior across commands

**Strategy 2: Multi-Strategy Search Execution**
- **Phrase Search**: Exact phrase matching for precise queries via `phrase.go`
- **Term Search**: Individual keyword searching via `term.go`  
- **Fuzzy Search**: Fallback for partial matches via `fuzzy.go`
- **Semantic Search**: Question intent analysis via `semantic.go`

**Strategy 3: Advanced Scoring and Merging**
- Multi-factor weighted scoring via `scoring.go`
- Intelligent result merging and deduplication
- Score normalization to 0.0-1.0 range with transparent reasoning
- Configurable scoring parameters for different question types

**Strategy 4: Context Enhancement**
- Function relationship analysis for comprehensive context
- Called function discovery for better AI understanding
- Result enhancement with related code chunks

This modular approach ensures that questions like "what's the entry point" successfully find `main` functions, while "how does indexing work" locates relevant indexing code, with consistent behavior across both `search` and `ask` commands.

### Intelligent Search System Architecture

The search system has been completely overhauled with professional-grade capabilities:

**Multi-Factor Scoring (Weighted Components)**
- Function name matching: 40% weight - highest priority for function-specific searches
- Exact phrase matching: 25% weight - important for literal query matches
- Query coverage: 20% weight - measures how many query terms are found
- Exact word matches: 10% weight - bonus for precise terminology
- Term frequency: 5% weight - slight boost for repeated relevant terms

**Score Normalization System**
- All scores normalized to 0.0-1.0 range with consistent 1.0 maximum
- Automatic score adjustment when highest result is below 0.95 threshold
- Transparent scoring with detailed match reasoning for each result

**Multi-Strategy Search Approach**
- **Phrase Search**: Exact phrase matching for precise queries
- **Term Search**: Individual keyword searching with intelligent merging
- **Fuzzy Search**: Fallback when insufficient precise results found
- **Result Merging**: Intelligent deduplication with score combination

**Configuration-Driven Parameters**
- 25+ configurable search parameters via config.yaml and environment variables
- Eliminates all hardcoded values for maximum flexibility
- Fine-tunable thresholds for different search strategies
- Comprehensive default values with production-ready settings

## Adding a New Language

1. **Implement `Parser` interface** in a new file in `internal/crawler/`.
2. **Update `GetParser`** in `internal/crawler/parser.go` to add the new language case.
3. **Add language to `config.yaml`** supported languages list.
4. **Add tests** for the new parser.

## Testing Strategy

### Unit Tests
- Each component should have tests covering its core logic.
- Mock external dependencies where necessary.

### Integration Tests
- The `index` and `search` commands act as end-to-end integration tests for the core pipeline.

## Performance Considerations

1. **Indexing Performance**
   - ✅ **Incremental updates**: Hash-based change detection skips unchanged files
   - ✅ **Deleted file cleanup**: Automatically removes stale entries from indexes
   - ✅ **Concurrent processing**: Multi-worker file processing for large codebases
   - ✅ **Memory efficiency**: Streaming file processing to handle large repositories

2. **Search Performance**
   - ✅ **Bleve optimization**: High-speed full-text search with custom mapping
   - ✅ **Result limiting**: Configurable result limits to prevent overwhelming responses
   - ✅ **Metadata filtering**: Efficient filtering by language, file path, and function names
   - ✅ **Intelligent scoring**: Multi-factor weighted scoring with 0.0-1.0 normalization
   - ✅ **Strategic search**: Three-layer approach with phrase, term, and fuzzy search
   - ✅ **Score transparency**: Detailed match reasoning for result validation

3. **AI Performance**
   - ✅ **Thinking mode disabled**: 3x faster responses for code explanation tasks
   - ✅ **Intelligent search**: Advanced scoring system reduces irrelevant responses
   - ✅ **Context optimization**: Relevant code chunk selection for focused responses
   - ✅ **Temperature tuning**: Low temperature (0.1) for consistent, factual explanations
   - ✅ **Result limiting**: Maximum 3-4 chunks per query for optimal AI context
   - ✅ **Quality focus**: Reduced overwhelming output (9-10 chunks) to focused results (1-5)

## Debugging

### Enable Debug Logging
Set the log level in `config.yaml` or via an environment variable:
```bash
export CENTIPEDE_LOGGING_LEVEL=debug
./build/centipede index .
```

### Configuration Debugging
Check current configuration values:
```bash
# View current config (including environment overrides)
./build/centipede config

# Test configuration with specific environment variables
CENTIPEDE_AI_THINKING_BUDGET=10 ./build/centipede ask "test question"

# Test search configuration parameters
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=5 ./build/centipede search "config"
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.1 ./build/centipede search "indexer"
```

### Advanced Search Configuration

The search system supports 25+ configurable parameters via `config.yaml` or environment variables:

**Core Search Parameters**
```bash
# Basic search limits and thresholds
CENTIPEDE_SEARCH_MAX_RESULTS=15
CENTIPEDE_SEARCH_SIMILARITY_THRESHOLD=0.8
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=3
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2

# Multi-strategy search thresholds
CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.3
CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.15
CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.05
```

**Scoring Weight Configuration**
```bash
# Base scores for different match types
CENTIPEDE_SEARCH_PHRASE_BASE_SCORE=0.8
CENTIPEDE_SEARCH_TERM_BASE_SCORE=0.4
CENTIPEDE_SEARCH_PARTIAL_BASE_SCORE=0.2

# Boost factors for match quality
CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.2
CENTIPEDE_SEARCH_EXACT_WORD_BOOST=0.2
CENTIPEDE_SEARCH_FREQUENCY_BOOST=0.1
```

**Term Processing Parameters**
```bash
# Minimum term lengths and result thresholds
CENTIPEDE_SEARCH_TERM_MIN_LENGTH=3
CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=5
CENTIPEDE_SEARCH_KEYWORD_MIN_LENGTH=4
CENTIPEDE_SEARCH_MAX_KEYWORDS=4
```

### Database Inspection
```bash
sqlite3 data/centipede.db
.tables
.schema code_chunks
SELECT * FROM file_metadata LIMIT 5;
```

### Search Index Inspection
The Bleve index is a directory of files. You can use the `bleve` CLI tool (install via `go get github.com/blevesearch/bleve/v2/cmd/bleve`) to inspect it.
```bash
# List documents in the index
bleve dump data/index
```
