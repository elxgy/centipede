# Advanced Search Configuration Guide

Centipede features a sophisticated intelligent search system with professional-grade scoring, multi-strategy search approaches, and comprehensive configurability. The system provides separate optimized configurations for the `search` command (focused precision) and the `ask` command (broader AI context gathering) using a **simplified configuration approach** without defaults.go complexity.

**Key Architecture Update**: As of the latest version, Centipede uses a **unified scoring configuration** system where scoring parameters (weights, adjustments, normalization factors) are shared between search and ask commands via a central `scoring:` section. This eliminates duplication while maintaining the flexibility to have command-specific search behavior parameters.

## Configuration Architecture

### Simplified Configuration System (No defaults.go)

Centipede uses a clean, hierarchical configuration system:

1. **Environment Variables** (highest priority) - Use `CENTIPEDE_` prefix
2. **config.yaml** (main configuration file) - Project-wide settings
3. **Built-in validation** (lowest priority) - Minimal fallbacks for essential values

This eliminates the complexity of the previous defaults.go system while providing complete configurability.

## Overview

The search system uses a modular architecture with separate parameter sets for different use cases:

- **`search` command**: Optimized for precise, focused results (typically 8-15 results)
- **`ask` command**: Optimized for comprehensive AI context gathering (typically 15-45 chunks)

Both commands use the same unified modular search package (`internal/search/`) with advanced multi-factor weighted scoring and automatic normalization, but with different thresholds and limits optimized for their specific purposes.

## Search Strategies

Centipede employs multiple complementary search strategies through its modular search architecture:

### 1. Phrase Search Strategy
- **Purpose**: Finds exact phrase matches for precise queries
- **When Used**: Always executed first for all searches
- **Best For**: Specific function names, exact code snippets, precise terminology
- **Dual-Chunk Support**: Searches both CodeChunks (functions) and ContextChunks (file context)
- **Example**: Searching for "calculateAdvancedScore" finds exact function matches

### 2. Term Search Strategy  
- **Purpose**: Searches individual keywords from your query
- **When Used**: Always executed after phrase search
- **Best For**: Broad searches with multiple concepts, exploratory queries
- **Dual-Chunk Support**: Leverages rich metadata from CodeChunks and contextual information from ContextChunks
- **Example**: Searching for "user authentication" searches both "user" and "authentication" separately

### 3. Fuzzy Search Strategy
- **Purpose**: Fallback for partial matches when precise results are insufficient
- **When Used**: Only when fewer than `min_results_for_fuzzy` results found
- **Best For**: Typos, similar terminology, broader concept matching
- **Universal Coverage**: Even unsupported file types are searchable via ContextChunks
- **Example**: Finds related functions when exact matches are insufficient

## Scoring System

### Multi-Factor Weighted Scoring with Dual-Chunk Support

Each search result receives a score based on five weighted factors, optimized for both CodeChunks and ContextChunks:

1. **Function Name Match (40% weight for CodeChunks)**
   - Highest priority for function-specific searches in CodeChunks
   - Also applies to file path matching for ContextChunks
   - Example: Searching "performSearch" highly ranks functions with "search" in their names

2. **Exact Phrase Match (25% weight)**
   - Important for literal query matches in both chunk types
   - Enhanced by rich metadata in CodeChunks (signatures, docstrings)
   - Example: "error handling" finds code containing that exact phrase

3. **Query Coverage (20% weight)**  
   - Measures percentage of query terms found in code
   - Benefits from comprehensive ContextChunk content including imports and globals
   - Example: For "user login validation", results containing all three terms score higher

4. **Exact Word Matches (10% weight)**
   - Bonus for precise terminology matches
   - Rewards exact word boundaries (not just substrings)
   - Example: "test" matches whole word "test" but not "testing"

5. **Term Frequency (5% weight)**
   - Slight boost for repeated relevant terms
   - Indicates depth of relevance to query
   - Capped to prevent overwhelming single terms

### Score Normalization

All scores are automatically normalized to a 0.0-1.0 range:
- **1.0**: Highest relevance (perfect or near-perfect match)
- **0.8-0.9**: Very high relevance
- **0.6-0.7**: Good relevance  
- **0.4-0.5**: Moderate relevance
- **0.2-0.3**: Low but acceptable relevance
- **< 0.2**: Filtered out (below minimum threshold)

## Configuration Parameters

The system provides two main configuration sections with different optimization goals, plus a shared scoring configuration used by both:

### Shared Scoring Configuration (`scoring:`)

Both `search` and `ask` commands use the same unified scoring system with these shared parameters:

#### Scoring Adjustments (Additive Penalties/Bonuses)
```yaml
scoring:
  adjustments:
    phrase_boost: 0.1           # Boost for exact phrase matches
    term_baseline: 0.0          # Baseline for term searches
    fuzzy_penalty: -0.05        # Small penalty for fuzzy searches
    semantic_penalty: -0.02     # Minimal penalty for semantic searches
    architectural_boost: 0.15   # Higher boost for architectural patterns
    context_penalty: -0.05      # Penalty for context chunks (ask only)
```

```bash
# Environment variable equivalents (shared by both commands)
export CENTIPEDE_SCORING_ADJUSTMENTS_PHRASE_BOOST=0.1
export CENTIPEDE_SCORING_ADJUSTMENTS_TERM_BASELINE=0.0
export CENTIPEDE_SCORING_ADJUSTMENTS_FUZZY_PENALTY=-0.05
export CENTIPEDE_SCORING_ADJUSTMENTS_SEMANTIC_PENALTY=-0.02
export CENTIPEDE_SCORING_ADJUSTMENTS_ARCHITECTURAL_BOOST=0.15
export CENTIPEDE_SCORING_ADJUSTMENTS_CONTEXT_PENALTY=-0.05
```

#### CodeChunk Scoring Weights (Shared)
```yaml
scoring:
  code_chunk_weights:
    phrase_match: 0.40      # Function signatures and exact code matches
    query_coverage: 0.25    # How much of query is covered
    exact_word: 0.20        # Precise terminology matches
    term_frequency: 0.10    # Repeated term relevance
    length_bonus: 0.05      # Bonus for comprehensive matches
```

```bash
# Environment variables for CodeChunk weights
export CENTIPEDE_SCORING_CODE_CHUNK_WEIGHTS_PHRASE_MATCH=0.40
export CENTIPEDE_SCORING_CODE_CHUNK_WEIGHTS_QUERY_COVERAGE=0.25
export CENTIPEDE_SCORING_CODE_CHUNK_WEIGHTS_EXACT_WORD=0.20
export CENTIPEDE_SCORING_CODE_CHUNK_WEIGHTS_TERM_FREQUENCY=0.10
export CENTIPEDE_SCORING_CODE_CHUNK_WEIGHTS_LENGTH_BONUS=0.05
```

#### ContextChunk Scoring Weights (Shared)
```yaml
scoring:
  context_chunk_weights:
    phrase_match: 0.50      # Higher weight for file context phrases
    query_coverage: 0.30    # File-level query coverage important
    exact_word: 0.15        # Word precision in documentation/comments
    term_frequency: 0.05    # Lower frequency weight for context
```

```bash
# Environment variables for ContextChunk weights  
export CENTIPEDE_SCORING_CONTEXT_CHUNK_WEIGHTS_PHRASE_MATCH=0.50
export CENTIPEDE_SCORING_CONTEXT_CHUNK_WEIGHTS_QUERY_COVERAGE=0.30
export CENTIPEDE_SCORING_CONTEXT_CHUNK_WEIGHTS_EXACT_WORD=0.15
export CENTIPEDE_SCORING_CONTEXT_CHUNK_WEIGHTS_TERM_FREQUENCY=0.05
```

#### Score Normalization Parameters (Shared)
```yaml
scoring:
  frequency_normalization_factor: 10.0    # Factor for normalizing term frequency scores
  length_bonus_query_threshold: 10       # Query length to trigger length bonus
  length_bonus_coverage_threshold: 0.8   # Coverage threshold for length bonus
```

```bash
# Environment variables for normalization
export CENTIPEDE_SCORING_FREQUENCY_NORMALIZATION_FACTOR=10.0
export CENTIPEDE_SCORING_LENGTH_BONUS_QUERY_THRESHOLD=10
export CENTIPEDE_SCORING_LENGTH_BONUS_COVERAGE_THRESHOLD=0.8
```

### Search Command Configuration (`search:`)

Optimized for precise, focused search results when using the `search` command:

#### Core Search Settings
```yaml
search:
  max_results: 15                # Maximum results from search strategies
  max_final_results: 8           # Maximum final results returned to user
  include_locations: false       # Include line/column location information  
  min_score_threshold: 0.4       # Higher threshold for precision
  phrase_search_threshold: 0.15  # Bleve threshold for phrase search
  term_search_threshold: 0.08    # Bleve threshold for term search
  fuzzy_search_threshold: 0.03   # Bleve threshold for fuzzy search
  min_results_for_fuzzy: 5       # Minimum results before enabling fuzzy search
```

```bash
# Environment variable equivalents (search command)
export CENTIPEDE_SEARCH_MAX_RESULTS=15
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=8
export CENTIPEDE_SEARCH_INCLUDE_LOCATIONS=false
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.4
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.15
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.08
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.03
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=5
```

### Ask Command Configuration (`ask:`)

Optimized for comprehensive AI context gathering when using the `ask` command:

#### AI Context Search Settings
```yaml
ask:
  max_results: 45                    # More initial results for comprehensive search
  max_final_results: 12              # More final results for AI analysis
  max_context_chunks: 36             # More context chunks for thorough coverage
  min_score_threshold: 0.08          # Lower threshold for broader matching
  phrase_search_threshold: 0.18      # Lower threshold for more phrase matches
  term_search_threshold: 0.09        # Lower threshold for more term matches
  fuzzy_search_threshold: 0.03       # Lower threshold for more fuzzy matches
  min_results_for_fuzzy: 2           # Earlier fuzzy search activation
  function_name_boost: 0.3           # Higher boost for function name matches
```

```bash
# Environment variable equivalents (ask command)
export CENTIPEDE_ASK_MAX_RESULTS=45
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=12
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=36
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.08
export CENTIPEDE_ASK_PHRASE_SEARCH_THRESHOLD=0.18
export CENTIPEDE_ASK_TERM_SEARCH_THRESHOLD=0.09
export CENTIPEDE_ASK_FUZZY_SEARCH_THRESHOLD=0.03
export CENTIPEDE_ASK_MIN_RESULTS_FOR_FUZZY=2
export CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.3
```

### Enhanced AI Features (Ask Command Only)

The `ask` command includes additional AI-optimized features:

#### Semantic Expansion
```yaml
ask:
  enable_semantic_expansion: true    # Enable semantic query expansion
  semantic_expansion_limit: 6        # Max semantic queries per expansion
```

```bash
# Environment variables
export CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true
export CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=6
```

#### Architectural Search  
```yaml
ask:
  enable_architectural_search: true  # Enable architectural pattern detection
  architectural_search_limit: 4      # Max architectural search results
```

```bash
# Environment variables
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true
export CENTIPEDE_ASK_ARCHITECTURAL_SEARCH_LIMIT=4
```

#### Context Enhancement
```yaml
ask:
  include_called_functions: true     # Include functions called by primary results
  max_called_functions: 10           # More called functions for richer context
  max_total_context_chunks: 15       # More total chunks for comprehensive AI analysis
```

```bash
# Environment variables
export CENTIPEDE_ASK_INCLUDE_CALLED_FUNCTIONS=true
export CENTIPEDE_ASK_MAX_CALLED_FUNCTIONS=10
export CENTIPEDE_ASK_MAX_TOTAL_CONTEXT_CHUNKS=15
```

### Shared Scoring Configuration
```

### Shared Scoring Configuration

Both `search` and `ask` commands share the same advanced scoring system, but can have different values:

#### Scoring Boost Factors
```yaml
search:
  function_name_boost: 0.2       # Score boost for function name matches

ask:
  function_name_boost: 0.3       # Higher boost for AI context
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.2

# Ask-specific overrides
export CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.3
```

#### Scoring Adjustments
```yaml
search:
  scoring_adjustments:
    phrase_boost: 0.1               # Boost for exact phrase matches
    term_baseline: 0.0              # Baseline for term searches
    fuzzy_penalty: -0.05            # Small penalty for fuzzy searches
    semantic_penalty: -0.02         # Minimal penalty for semantic searches
    architectural_boost: 0.15       # Higher boost for architectural patterns
    context_penalty: -0.05          # Penalty for context chunks vs code chunks

ask:
  scoring_adjustments:
    phrase_boost: 0.1               # Same adjustments for ask command
    term_baseline: 0.0              
    fuzzy_penalty: -0.05            
    semantic_penalty: -0.02         
    architectural_boost: 0.15       
    context_penalty: -0.05          # Context chunk penalty
```

```bash
# Environment variables (shared by both commands)
export CENTIPEDE_SEARCH_SCORING_PHRASE_BOOST=0.1
export CENTIPEDE_SEARCH_SCORING_TERM_BASELINE=0.0
export CENTIPEDE_SEARCH_SCORING_FUZZY_PENALTY=-0.05
export CENTIPEDE_SEARCH_SCORING_SEMANTIC_PENALTY=-0.02
export CENTIPEDE_SEARCH_SCORING_ARCHITECTURAL_BOOST=0.15
export CENTIPEDE_SEARCH_SCORING_CONTEXT_PENALTY=-0.05

# Ask-specific scoring adjustments
export CENTIPEDE_ASK_SCORING_PHRASE_BOOST=0.1
export CENTIPEDE_ASK_SCORING_TERM_BASELINE=0.0
export CENTIPEDE_ASK_SCORING_FUZZY_PENALTY=-0.05
export CENTIPEDE_ASK_SCORING_SEMANTIC_PENALTY=-0.02
export CENTIPEDE_ASK_SCORING_ARCHITECTURAL_BOOST=0.15
export CENTIPEDE_ASK_SCORING_CONTEXT_PENALTY=-0.05
```

### Advanced Scoring Weights Configuration

The search system uses sophisticated dual-chunk scoring with different weights for CodeChunks and ContextChunks:

#### CodeChunk Scoring Weights
```yaml
search:
  code_chunk_weights:
    phrase_match: 0.40      # Function signatures and exact code matches
    query_coverage: 0.25    # How much of query is covered
    exact_word: 0.20        # Precise terminology matches
    term_frequency: 0.10    # Repeated term relevance
    length_bonus: 0.05      # Bonus for comprehensive matches

ask:
  code_chunk_weights:
    phrase_match: 0.40      # Same weights for consistency
    query_coverage: 0.25    
    exact_word: 0.20        
    term_frequency: 0.10    
    length_bonus: 0.05      
```

#### ContextChunk Scoring Weights
```yaml
search:
  context_chunk_weights:
    phrase_match: 0.50      # Higher weight for file context phrases
    query_coverage: 0.30    # File-level query coverage important
    exact_word: 0.15        # Word precision in documentation/comments
    term_frequency: 0.05    # Lower frequency weight for context

ask:
  context_chunk_weights:
    phrase_match: 0.50      # Same context weights
    query_coverage: 0.30    
    exact_word: 0.15        
    term_frequency: 0.05    
```

```bash
# Environment variables for CodeChunk weights
export CENTIPEDE_SEARCH_CODE_CHUNK_WEIGHTS_PHRASE_MATCH=0.40
export CENTIPEDE_SEARCH_CODE_CHUNK_WEIGHTS_QUERY_COVERAGE=0.25
export CENTIPEDE_SEARCH_CODE_CHUNK_WEIGHTS_EXACT_WORD=0.20
export CENTIPEDE_SEARCH_CODE_CHUNK_WEIGHTS_TERM_FREQUENCY=0.10
export CENTIPEDE_SEARCH_CODE_CHUNK_WEIGHTS_LENGTH_BONUS=0.05

# Environment variables for ContextChunk weights  
export CENTIPEDE_SEARCH_CONTEXT_CHUNK_WEIGHTS_PHRASE_MATCH=0.50
export CENTIPEDE_SEARCH_CONTEXT_CHUNK_WEIGHTS_QUERY_COVERAGE=0.30
export CENTIPEDE_SEARCH_CONTEXT_CHUNK_WEIGHTS_EXACT_WORD=0.15
export CENTIPEDE_SEARCH_CONTEXT_CHUNK_WEIGHTS_TERM_FREQUENCY=0.05

# Ask command can override with ASK prefix if needed
export CENTIPEDE_ASK_CODE_CHUNK_WEIGHTS_PHRASE_MATCH=0.40
export CENTIPEDE_ASK_CONTEXT_CHUNK_WEIGHTS_PHRASE_MATCH=0.50
```

### Advanced Score Normalization Parameters

#### Frequency Normalization
```yaml
search:
  frequency_normalization_factor: 10.0    # Factor for normalizing term frequency scores

ask:
  frequency_normalization_factor: 10.0    # Same normalization for consistency
```

```bash
# Environment variables
export CENTIPEDE_SEARCH_FREQUENCY_NORMALIZATION_FACTOR=10.0
export CENTIPEDE_ASK_FREQUENCY_NORMALIZATION_FACTOR=10.0
```

#### Length Bonus Configuration
```yaml
search:
  length_bonus_query_threshold: 10       # Query length to trigger length bonus
  length_bonus_coverage_threshold: 0.8   # Coverage threshold for length bonus

ask:
  length_bonus_query_threshold: 10       # Same thresholds for ask command
  length_bonus_coverage_threshold: 0.8   
```

```bash
# Environment variables
export CENTIPEDE_SEARCH_LENGTH_BONUS_QUERY_THRESHOLD=10
export CENTIPEDE_SEARCH_LENGTH_BONUS_COVERAGE_THRESHOLD=0.8
export CENTIPEDE_ASK_LENGTH_BONUS_QUERY_THRESHOLD=10
export CENTIPEDE_ASK_LENGTH_BONUS_COVERAGE_THRESHOLD=0.8
```

### Term Processing Settings

#### Term Length and Processing
```yaml
search:
  term_min_length: 3             # Minimum length for search terms
  keyword_min_length: 3          # Minimum keyword length 
  max_keywords: 6                # Maximum keywords to extract

ask:
  # Inherits from search section unless overridden
  # Ask command may have different keyword processing needs
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_TERM_MIN_LENGTH=3
export CENTIPEDE_SEARCH_KEYWORD_MIN_LENGTH=3
export CENTIPEDE_SEARCH_MAX_KEYWORDS=6

# Ask-specific overrides (if needed)
export CENTIPEDE_ASK_TERM_MIN_LENGTH=3
export CENTIPEDE_ASK_KEYWORD_MIN_LENGTH=3
export CENTIPEDE_ASK_MAX_KEYWORDS=6
```

### AI Context Search Settings

These settings specifically control how the `ask` command searches for context:

```yaml
ask:
  max_results: 30
  max_context_chunks: 8
  max_total_context_chunks: 15
  
  # Intelligent Search Configuration
  phrase_search_threshold: 0.15
  term_search_threshold: 0.08
  fuzzy_search_threshold: 0.03
  function_name_boost: 0.2
  term_min_length: 3
  min_results_for_fuzzy: 2
  max_final_results: 12
  min_score_threshold: 0.05

  # Context Enhancement Configuration
  include_called_functions: true
  max_called_functions: 12
```

```bash
# Environment variable equivalents
export CENTIPEDE_ASK_MAX_RESULTS=30
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=8
export CENTIPEDE_ASK_MAX_TOTAL_CONTEXT_CHUNKS=15
export CENTIPEDE_ASK_PHRASE_SEARCH_THRESHOLD=0.15
export CENTIPEDE_ASK_TERM_SEARCH_THRESHOLD=0.08
export CENTIPEDE_ASK_FUZZY_SEARCH_THRESHOLD=0.03
export CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.2
export CENTIPEDE_ASK_TERM_MIN_LENGTH=3
export CENTIPEDE_ASK_MIN_RESULTS_FOR_FUZZY=2
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=12
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.05
export CENTIPEDE_ASK_INCLUDE_CALLED_FUNCTIONS=true
export CENTIPEDE_ASK_MAX_CALLED_FUNCTIONS=12
```

## Tuning Guidelines

### For the Search Command (Focused Results)

#### For More Precise Results
If you're getting too many results from `search` command:

```bash
# Raise the minimum score threshold
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.6

# Decrease final result limit
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=3

# Raise search strategy thresholds
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.3
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.15
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.1
```

#### For More Results from Search Command
If you're getting too few results from `search` command:

```bash
# Lower the minimum score threshold
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2

# Increase final result limit
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=12

# Lower search strategy thresholds
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.1
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.05
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.02
```

### For the Ask Command (AI Context)

#### For Better AI Context Quality
If AI responses lack sufficient context:

```bash
# Increase context gathering
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=20

# Lower thresholds for broader context
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.05
export CENTIPEDE_ASK_TERM_SEARCH_THRESHOLD=0.05

# Enable more semantic expansion
export CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=10
```

#### For Faster AI Responses
If AI responses are too slow due to too much context:

```bash
# Reduce context gathering
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=20
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=8

# Raise thresholds for more focused context
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.15
export CENTIPEDE_ASK_PHRASE_SEARCH_THRESHOLD=0.3

# Reduce semantic expansion
export CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=3
```

### For Function-Focused Searches (Both Commands)
To prioritize function name matches:

```bash
# Increase function name boost for search command
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4

# Increase function name boost for ask command  
export CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.5
```

## Use Cases and Examples

### Scenario 1: Finding Specific Functions with Search Command
**Command**: `./build/centipede search "CreateBleveIndexer"`
**Best Configuration**:
```bash
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4  # Higher function name priority
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2  # Lower threshold for exact matches
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=1  # Usually only need one result
```

### Scenario 2: Understanding a System Component with Ask Command
**Command**: `./build/centipede ask "How does the indexing work?"`
**Best Configuration**:
```bash
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=15  # More results for broader understanding
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.05  # Lower threshold for exploratory search
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=40  # More context for AI
export CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true  # Enable semantic expansion
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true  # Enable architectural patterns
```

### Scenario 3: Finding Error Handling Patterns (Both Commands)
**Search Command**: `./build/centipede search "error handling"`
**Ask Command**: `./build/centipede ask "How is error handling implemented?"`

**Best Configuration**:
```bash
# For search command (focused results)
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4  # Higher function name priority
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=6  # Multiple patterns expected

# For ask command (comprehensive context)
export CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.5  # Higher function name priority
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=20  # More patterns for AI analysis
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50  # Comprehensive error handling context
```

### Scenario 4: Debugging with Partial Information
**Search Command**: `./build/centipede search "authent"` (typo or partial)
**Ask Command**: `./build/centipede ask "What authentication methods are used?"`

**Best Configuration**:
```bash
# For search command (typo tolerance)
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.02  # Lower fuzzy threshold
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=1  # Enable fuzzy quickly

# For ask command (broad authentication context)
export CENTIPEDE_ASK_FUZZY_SEARCH_THRESHOLD=0.02  # Lower fuzzy threshold
export CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true  # Find related auth concepts
export CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=8  # More semantic queries
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true  # Find auth architecture
```

### Scenario 5: Code Architecture Overview (Ask Command)
**Command**: `./build/centipede ask "What is the overall architecture of this system?"`
**Best Configuration**:
```bash
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true  # Essential for overview
export CENTIPEDE_ASK_ARCHITECTURAL_SEARCH_LIMIT=8  # More architectural results
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=60  # Comprehensive system view
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=25  # Broad coverage
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.03  # Very inclusive threshold
export CENTIPEDE_ASK_SCORING_ARCHITECTURAL_BOOST=0.3  # Higher architectural boost
```

## Performance Considerations

### Search vs Ask Command Trade-offs

**Search Command (Optimized for Speed)**:
- Higher thresholds filter results earlier
- Lower result limits reduce processing overhead
- Focused on precise matches for faster responses
- Default: 8 final results, 0.4 minimum threshold

**Ask Command (Optimized for Comprehensive Context)**:
- Lower thresholds gather more context for AI analysis
- Higher result limits provide comprehensive coverage
- Additional features like semantic expansion and architectural search
- Default: 12 final results, 0.08 minimum threshold

### Tuning for Performance

**For Faster Search Command**:
```bash
# Increase thresholds to filter results earlier
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.6
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.3

# Decrease result limits to reduce processing
export CENTIPEDE_SEARCH_MAX_RESULTS=10
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=3
```

**For Faster Ask Command**:
```bash
# Reduce context gathering for faster AI responses
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=20
export CENTIPEDE_ASK_MAX_FINAL_RESULTS=8

# Disable expensive features if not needed
export CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=false
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=false

# Increase thresholds
export CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.15
```

**For Better Quality (May Impact Performance)**:
```bash
# Search command: enable fuzzy search more readily
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=2
export CENTIPEDE_SEARCH_MAX_RESULTS=20

# Ask command: enable all features
export CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true
export CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=8
export CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true
export CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50
```

### Memory Usage

The search system is designed to be memory-efficient:
- Results are processed in streams, not loaded entirely into memory
- Duplicate detection uses efficient map-based approaches
- Score calculation is performed on-demand

## Troubleshooting

### No Results Found
1. **Check if code is indexed**: Run `./build/centipede index .` first
2. **Lower thresholds**: Try `CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.05`
3. **Check query terms**: Ensure terms are at least `term_min_length` characters
4. **Enable debug logging**: `CENTIPEDE_LOGGING_LEVEL=debug`

### Too Many Irrelevant Results  
1. **Raise minimum score**: `CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.4`
2. **Limit final results**: `CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=2`
3. **Increase search thresholds**: Raise phrase/term/fuzzy thresholds

### Inconsistent Scoring
1. **Check normalization**: Scores should always be 0.0-1.0 range
2. **Verify configuration**: Use `./build/centipede config` to see active settings
3. **Test with known queries**: Use simple function names to verify scoring

### Poor Function Name Matching
1. **For search command**: `CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4`
2. **For ask command**: `CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.5`
3. **Lower phrase threshold**: `CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2`
4. **Adjust shared scoring**: `CENTIPEDE_SCORING_ADJUSTMENTS_PHRASE_BOOST=0.2`
5. **Check function name extraction**: Verify your language parser is working correctly

### Ask Command Providing Poor Context
1. **Increase context chunks**: `CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50`
2. **Enable semantic expansion**: `CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true`
3. **Enable architectural search**: `CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true`
4. **Lower score threshold**: `CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.05`
5. **Increase semantic limit**: `CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=10`

### Search Command Too Broad/Narrow
1. **Too broad**: Increase `CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD` and decrease `CENTIPEDE_SEARCH_MAX_FINAL_RESULTS`
2. **Too narrow**: Decrease `CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD` and increase `CENTIPEDE_SEARCH_MAX_FINAL_RESULTS`
3. **Enable fuzzy earlier**: `CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=2`

## Configuration Reference

For reference, here are the configuration parameters used by both search commands:

### Shared Scoring Configuration
```yaml
# Shared Scoring Configuration (used by both search and ask commands)
scoring:
  # Scoring Adjustments (additive penalties/bonuses)
  adjustments:
    phrase_boost: 0.1           # Boost for exact phrase matches
    term_baseline: 0.0          # Baseline for term searches
    fuzzy_penalty: -0.05        # Small penalty for fuzzy searches
    semantic_penalty: -0.02     # Minimal penalty for semantic searches
    architectural_boost: 0.15   # Higher boost for architectural patterns
    context_penalty: -0.05      # Penalty for context chunks (ask only)

  # Scoring Weights for CodeChunks
  code_chunk_weights:
    phrase_match: 0.40
    query_coverage: 0.25
    exact_word: 0.20
    term_frequency: 0.10
    length_bonus: 0.05
  
  # Scoring Weights for ContextChunks  
  context_chunk_weights:
    phrase_match: 0.50
    query_coverage: 0.30
    exact_word: 0.15
    term_frequency: 0.05

  # Score Normalization Parameters
  frequency_normalization_factor: 10.0
  length_bonus_query_threshold: 10
  length_bonus_coverage_threshold: 0.8
```

### Search Command Configuration
```yaml
search:
  max_results: 15
  include_locations: false
  phrase_search_threshold: 0.2
  term_search_threshold: 0.1
  fuzzy_search_threshold: 0.05
  function_name_boost: 0.2
  term_min_length: 3
  min_results_for_fuzzy: 5
  max_final_results: 8
  min_score_threshold: 0.4
  include_called_functions: true
  max_called_functions: 10
  max_total_context_chunks: 10
```

### Ask Command Configuration  
```yaml
ask:
  max_results: 30
  max_context_chunks: 8
  max_total_context_chunks: 15
  phrase_search_threshold: 0.15
  term_search_threshold: 0.08
  fuzzy_search_threshold: 0.03
  function_name_boost: 0.2
  term_min_length: 3
  min_results_for_fuzzy: 2
  max_final_results: 12
  min_score_threshold: 0.05
  include_called_functions: true
  max_called_functions: 12
  enable_semantic_expansion: true
  semantic_expansion_limit: 6
  enable_architectural_search: true
  architectural_search_limit: 4
```

### Shared Configuration (Used by Both Commands)
```yaml
# Common command-specific parameters (can be overridden per command)
term_min_length: 3
function_name_boost: 0.2  # (ask command may override to 0.3)
```

**Note**: The main scoring configuration is now unified in the `scoring:` section at the top level and shared by both search and ask commands. This eliminates duplication and ensures consistent scoring behavior.

These defaults are optimized for different use cases:
- **Search defaults**: Focused precision for direct code search
- **Ask defaults**: Comprehensive context gathering for AI analysis

## Configuration Validation

The system validates all configuration parameters on startup. Invalid values will result in clear error messages. Some validations include:

- Score thresholds must be between 0.0 and 1.0
- Result limits must be positive integers
- Term lengths must be at least 1 character
- Boost factors should typically be between 0.0 and 1.0

## Advanced Configuration Patterns

### Profile-Based Configuration

You can create different configuration profiles for different use cases:

**Development Profile** (`.env.dev`):
```bash
# Search optimized for exploration
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=12
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2
CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=2

# Ask optimized for comprehensive analysis
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50
CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true
CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=10

CENTIPEDE_LOGGING_LEVEL=debug
```

**Production Profile** (`.env.prod`):
```bash
# Search optimized for precision and speed
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=5
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.5

# Ask optimized for efficiency
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=25
CENTIPEDE_ASK_MAX_FINAL_RESULTS=10

CENTIPEDE_LOGGING_LEVEL=info
```

**Research Profile** (`.env.research`):
```bash
# Search with maximum exploration
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=15
CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=1
CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.01

# Ask with maximum context gathering
CENTIPEDE_ASK_MAX_FINAL_RESULTS=30
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=80
CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.02
CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true
CENTIPEDE_ASK_SEMANTIC_EXPANSION_LIMIT=15
CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true
```

### Project-Specific Optimization

Different codebases may benefit from different configurations:

**Large Enterprise Codebase**:
```bash
# Search: Higher thresholds to filter noise
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.6
CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=5

# Ask: Focus on function-level analysis
CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.5
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=30
CENTIPEDE_ASK_ENABLE_ARCHITECTURAL_SEARCH=true
```

**Small Focused Project**:
```bash
# Search: Lower thresholds for broader results
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2
CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=1
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=10

# Ask: Comprehensive context for small codebase
CENTIPEDE_ASK_MIN_SCORE_THRESHOLD=0.05
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=60
CENTIPEDE_ASK_MAX_FINAL_RESULTS=20
```

**Documentation-Heavy Project**:
```bash
# Search: Focus on function name matching for documentation queries
CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4
CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.1  # Lower for broader phrase matching

# Ask: More context for documentation analysis
CENTIPEDE_ASK_FUNCTION_NAME_BOOST=0.4
CENTIPEDE_ASK_MAX_CONTEXT_CHUNKS=50
CENTIPEDE_ASK_ENABLE_SEMANTIC_EXPANSION=true
```

The search system's flexibility allows you to optimize both the `search` and `ask` commands independently for your specific codebase characteristics and usage patterns.