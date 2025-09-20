# Advanced Search Configuration Guide

Centipede features a sophisticated intelligent search system with professional-grade scoring, multi-strategy search approaches, and comprehensive configurability. This guide explains how to customize and optimize the search behavior for your specific needs.

## Overview

The search system uses a multi-factor weighted scoring algorithm with automatic normalization to provide consistent, relevant results. Instead of returning overwhelming amounts of results (9-10+ chunks), it focuses on delivering high-quality, relevant matches (typically 1-5 results) with transparent scoring explanations.

## Search Strategies

Centipede employs three complementary search strategies that work together:

### 1. Phrase Search Strategy
- **Purpose**: Finds exact phrase matches for precise queries
- **When Used**: Always executed first for all searches
- **Best For**: Specific function names, exact code snippets, precise terminology
- **Example**: Searching for "calculateAdvancedScore" finds exact function matches

### 2. Term Search Strategy  
- **Purpose**: Searches individual keywords from your query
- **When Used**: Always executed after phrase search
- **Best For**: Broad searches with multiple concepts, exploratory queries
- **Example**: Searching for "user authentication" searches both "user" and "authentication" separately

### 3. Fuzzy Search Strategy
- **Purpose**: Fallback for partial matches when precise results are insufficient
- **When Used**: Only when fewer than `min_results_for_fuzzy` results found
- **Best For**: Typos, similar terminology, broader concept matching
- **Example**: Finds related functions when exact matches are insufficient

## Scoring System

### Multi-Factor Weighted Scoring

Each search result receives a score based on five weighted factors:

1. **Function Name Match (40% weight)**
   - Highest priority for function-specific searches
   - Triggers when query appears in function name
   - Example: Searching "performSearch" highly ranks functions with "search" in their names

2. **Exact Phrase Match (25% weight)**
   - Important for literal query matches
   - Triggers when complete query phrase found in code
   - Example: "error handling" finds code containing that exact phrase

3. **Query Coverage (20% weight)**  
   - Measures percentage of query terms found in code
   - Rewards results that contain multiple query terms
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

### Core Search Settings

#### Result Limits
```yaml
search:
  max_results: 15                # Maximum results from individual search strategies
  max_final_results: 3           # Maximum final results returned to user
  min_results_for_fuzzy: 5       # Minimum results before enabling fuzzy search
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_MAX_RESULTS=15
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=3
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=5
```

#### Score Thresholds
```yaml
search:
  min_score_threshold: 0.2       # Minimum score to include in results
  phrase_search_threshold: 0.3   # Bleve threshold for phrase search
  term_search_threshold: 0.15    # Bleve threshold for term search  
  fuzzy_search_threshold: 0.05   # Bleve threshold for fuzzy search
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.2
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.3
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.15
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.05
```

### Advanced Scoring Configuration

#### Base Scoring Weights
```yaml
search:
  phrase_base_score: 0.8         # Base score for phrase matches
  term_base_score: 0.4           # Base score for term matches
  partial_base_score: 0.2        # Base score for partial matches
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_PHRASE_BASE_SCORE=0.8
export CENTIPEDE_SEARCH_TERM_BASE_SCORE=0.4
export CENTIPEDE_SEARCH_PARTIAL_BASE_SCORE=0.2
```

#### Scoring Boost Factors
```yaml
search:
  function_name_boost: 0.2       # Score boost for function name matches
  exact_word_boost: 0.2          # Score boost for exact word matches
  frequency_boost: 0.1           # Score boost per additional occurrence
  existing_result_boost: 0.1     # Score boost for terms in existing results
```

```bash
# Environment variable equivalents  
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.2
export CENTIPEDE_SEARCH_EXACT_WORD_BOOST=0.2
export CENTIPEDE_SEARCH_FREQUENCY_BOOST=0.1
export CENTIPEDE_SEARCH_EXISTING_RESULT_BOOST=0.1
```

### Term Processing Settings

#### Term Length and Processing
```yaml
search:
  term_min_length: 3             # Minimum length for search terms
  keyword_min_length: 4          # Minimum keyword length for AI context search
  max_keywords: 4                # Maximum keywords to extract for AI searches
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_TERM_MIN_LENGTH=3
export CENTIPEDE_SEARCH_KEYWORD_MIN_LENGTH=4
export CENTIPEDE_SEARCH_MAX_KEYWORDS=4
```

### AI Context Search Settings

These settings specifically control how the `ask` command searches for context:

```yaml
search:
  max_context_chunks: 4          # Maximum chunks sent to AI
  full_query_limit: 8            # Max results from full question search
  full_query_threshold: 0.2      # Minimum score for full question results
  keyword_limit: 3               # Max results from keyword search
  keyword_threshold: 0.15        # Minimum score for keyword results
  fallback_limit: 2              # Max results from fallback search
  fallback_threshold: 0.1        # Minimum score for fallback results
```

```bash
# Environment variable equivalents
export CENTIPEDE_SEARCH_MAX_CONTEXT_CHUNKS=4
export CENTIPEDE_SEARCH_FULL_QUERY_LIMIT=8
export CENTIPEDE_SEARCH_FULL_QUERY_THRESHOLD=0.2
export CENTIPEDE_SEARCH_KEYWORD_LIMIT=3
export CENTIPEDE_SEARCH_KEYWORD_THRESHOLD=0.15
export CENTIPEDE_SEARCH_FALLBACK_LIMIT=2
export CENTIPEDE_SEARCH_FALLBACK_THRESHOLD=0.1
```

## Tuning Guidelines

### For More Results
If you're getting too few results, try:

```bash
# Lower the minimum score threshold
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.1

# Increase final result limit
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=7

# Lower search strategy thresholds
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.1
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.03
```

### For Higher Quality Results
If you're getting too many irrelevant results, try:

```bash
# Raise the minimum score threshold
export CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.4

# Decrease final result limit
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=2

# Raise search strategy thresholds
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.4
export CENTIPEDE_SEARCH_TERM_SEARCH_THRESHOLD=0.2
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.1
```

### For Function-Focused Searches
To prioritize function name matches:

```bash
# Increase function name boost
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.3

# Increase phrase base score (functions often match phrases)
export CENTIPEDE_SEARCH_PHRASE_BASE_SCORE=0.9
```

### For Broad Exploratory Searches
To find more diverse results:

```bash
# Enable fuzzy search more readily
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=3

# Increase maximum results
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=8

# Boost partial matches
export CENTIPEDE_SEARCH_PARTIAL_BASE_SCORE=0.3
```

## Use Cases and Examples

### Scenario 1: Finding Specific Functions
**Query**: `"CreateBleveIndexer"`
**Best Configuration**:
```bash
export CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4  # Higher function name priority
export CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2  # Lower threshold for exact matches
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=1  # Usually only need one result
```

### Scenario 2: Understanding a System Component  
**Query**: `"how does indexing work"`
**Best Configuration**:
```bash
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=5  # More results for broader understanding
export CENTIPEDE_SEARCH_KEYWORD_THRESHOLD=0.1  # Lower threshold for exploratory search
export CENTIPEDE_SEARCH_MAX_CONTEXT_CHUNKS=6  # More context for AI
```

### Scenario 3: Finding Error Handling Patterns
**Query**: `"error handling"`
**Best Configuration**:
```bash
export CENTIPEDE_SEARCH_PHRASE_BASE_SCORE=0.9  # Prioritize exact phrase matches
export CENTIPEDE_SEARCH_EXACT_WORD_BOOST=0.3  # Boost exact word matches
export CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=6  # Multiple patterns expected
```

### Scenario 4: Debugging with Partial Information
**Query**: `"authent"` (typo or partial)
**Best Configuration**:
```bash
export CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.02  # Lower fuzzy threshold
export CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=1  # Enable fuzzy quickly
export CENTIPEDE_SEARCH_PARTIAL_BASE_SCORE=0.4  # Higher partial match value
```

## Performance Considerations

### Search Speed vs. Quality Trade-offs

**For Faster Searches**:
- Increase `min_score_threshold` to filter results earlier
- Decrease `max_results` to limit Bleve search scope
- Reduce `max_final_results` to limit processing

**For Better Quality**:
- Enable fuzzy search more readily (`min_results_for_fuzzy: 2`)
- Increase `max_results` for broader initial search
- Use higher base scores for preferred match types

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
1. **Increase function boost**: `CENTIPEDE_SEARCH_FUNCTION_NAME_BOOST=0.4`
2. **Lower phrase threshold**: `CENTIPEDE_SEARCH_PHRASE_SEARCH_THRESHOLD=0.2`
3. **Check function name extraction**: Verify your language parser is working correctly

## Default Values Reference

For reference, here are all the default values used by the search system:

```yaml
search:
  max_results: 15
  similarity_threshold: 0.8
  context_window: 10
  max_context_chunks: 4
  full_query_limit: 8
  full_query_threshold: 0.2
  keyword_limit: 3
  keyword_threshold: 0.15
  keyword_min_length: 4
  max_keywords: 4
  fallback_limit: 2
  fallback_threshold: 0.1
  phrase_search_threshold: 0.3
  term_search_threshold: 0.15
  fuzzy_search_threshold: 0.05
  phrase_base_score: 0.8
  term_base_score: 0.4
  partial_base_score: 0.2
  function_name_boost: 0.2
  exact_word_boost: 0.2
  frequency_boost: 0.1
  existing_result_boost: 0.1
  term_min_length: 3
  min_results_for_fuzzy: 5
  max_final_results: 3
  min_score_threshold: 0.2
```

These defaults are designed to provide excellent results for most codebases while maintaining fast performance. Adjust them based on your specific needs and codebase characteristics.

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
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=8
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.1
CENTIPEDE_LOGGING_LEVEL=debug
```

**Production Profile** (`.env.prod`):
```bash
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=3
CENTIPEDE_SEARCH_MIN_SCORE_THRESHOLD=0.3
CENTIPEDE_LOGGING_LEVEL=info
```

**Research Profile** (`.env.research`):
```bash
CENTIPEDE_SEARCH_MAX_FINAL_RESULTS=10
CENTIPEDE_SEARCH_MIN_RESULTS_FOR_FUZZY=1
CENTIPEDE_SEARCH_FUZZY_SEARCH_THRESHOLD=0.01
CENTIPEDE_SEARCH_MAX_CONTEXT_CHUNKS=8
```

### Project-Specific Optimization

Different codebases may benefit from different configurations:

**Large Enterprise Codebase**:
- Higher thresholds to filter noise
- Focus on function name matching
- Limit results for performance

**Small Focused Project**:
- Lower thresholds for broader results
- Enable fuzzy search readily
- Higher result limits

**Documentation-Heavy Project**:
- Boost phrase matching for documentation queries
- Increase context chunks for AI
- Lower function name boost

The search system's flexibility allows you to optimize for your specific codebase characteristics and search patterns.