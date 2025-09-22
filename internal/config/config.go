package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the Centipede application
type Config struct {
	Project  ProjectConfig  `mapstructure:"project"`
	Indexing IndexingConfig `mapstructure:"indexing"`
	Search   SearchConfig   `mapstructure:"search"`
	Ask      AskConfig      `mapstructure:"ask"`
	AI       AIConfig       `mapstructure:"ai"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

// ProjectConfig holds project-specific configuration
type ProjectConfig struct {
	RootPath        string   `mapstructure:"root_path"`
	ExcludePatterns []string `mapstructure:"exclude_patterns"`
}

// IndexingConfig holds indexing-specific configuration
type IndexingConfig struct {
	BatchSize   int                `mapstructure:"batch_size"`
	MaxFileSize int64              `mapstructure:"max_file_size"`
	Languages   []string           `mapstructure:"languages"`
	Workers     int                `mapstructure:"workers"`
	Mapping     IndexMappingConfig `mapstructure:"mapping"`
}

// IndexMappingConfig holds the configuration for the Bleve index mapping.
type IndexMappingConfig struct {
	DefaultAnalyzer       string `mapstructure:"default_analyzer"`
	ContentFieldAnalyzer  string `mapstructure:"content_field_analyzer"`
	FuncNameFieldAnalyzer string `mapstructure:"func_name_field_analyzer"`
	LangFieldAnalyzer     string `mapstructure:"lang_field_analyzer"`
	ContentFieldName      string `mapstructure:"content_field_name"`
	FuncNameFieldName     string `mapstructure:"func_name_field_name"`
	LangFieldName         string `mapstructure:"lang_field_name"`
	EmbeddingFieldName    string `mapstructure:"embedding_field_name"`
	CodeChunkDocName      string `mapstructure:"code_chunk_doc_name"`
}

// SearchConfig holds search-specific configuration
type SearchConfig struct {
	MaxResults          int     `mapstructure:"max_results"`
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	ContextWindow       int     `mapstructure:"context_window"`
	IncludeLocations    bool    `mapstructure:"include_locations"`
	// AI Context Search Configuration
	MaxContextChunks   int     `mapstructure:"max_context_chunks"`
	FullQueryLimit     int     `mapstructure:"full_query_limit"`
	FullQueryThreshold float64 `mapstructure:"full_query_threshold"`
	KeywordLimit       int     `mapstructure:"keyword_limit"`
	KeywordThreshold   float64 `mapstructure:"keyword_threshold"`
	KeywordMinLength   int     `mapstructure:"keyword_min_length"`
	MaxKeywords        int     `mapstructure:"max_keywords"`
	FallbackLimit      int     `mapstructure:"fallback_limit"`
	FallbackThreshold  float64 `mapstructure:"fallback_threshold"`
	// Intelligent Search Configuration
	PhraseSearchThreshold float64 `mapstructure:"phrase_search_threshold"`
	TermSearchThreshold   float64 `mapstructure:"term_search_threshold"`
	FuzzySearchThreshold  float64 `mapstructure:"fuzzy_search_threshold"`
	PhraseBaseScore       float64 `mapstructure:"phrase_base_score"`
	TermBaseScore         float64 `mapstructure:"term_base_score"`
	PartialBaseScore      float64 `mapstructure:"partial_base_score"`
	FunctionNameBoost     float64 `mapstructure:"function_name_boost"`
	ExactWordBoost        float64 `mapstructure:"exact_word_boost"`
	FrequencyBoost        float64 `mapstructure:"frequency_boost"`
	ExistingResultBoost   float64 `mapstructure:"existing_result_boost"`
	TermMinLength         int     `mapstructure:"term_min_length"`
	MinResultsForFuzzy    int     `mapstructure:"min_results_for_fuzzy"`
	MaxFinalResults       int     `mapstructure:"max_final_results"`
	MinScoreThreshold     float64 `mapstructure:"min_score_threshold"`
	// Context Enhancement Configuration
	IncludeCalledFunctions bool `mapstructure:"include_called_functions"`
	MaxCalledFunctions     int  `mapstructure:"max_called_functions"`
	CalledFunctionDepth    int  `mapstructure:"called_function_depth"`
	MaxTotalContextChunks  int  `mapstructure:"max_total_context_chunks"`
	// Search Type Scoring Adjustments
	ScoringAdjustments ScoringAdjustments `mapstructure:"scoring_adjustments"`
}

// AskConfig holds ask command specific configuration
type AskConfig struct {
	// Search behavior for AI context gathering
	MaxResults            int     `mapstructure:"max_results"`
	MaxFinalResults       int     `mapstructure:"max_final_results"`
	MaxContextChunks      int     `mapstructure:"max_context_chunks"`
	MinScoreThreshold     float64 `mapstructure:"min_score_threshold"`
	PhraseSearchThreshold float64 `mapstructure:"phrase_search_threshold"`
	TermSearchThreshold   float64 `mapstructure:"term_search_threshold"`
	FuzzySearchThreshold  float64 `mapstructure:"fuzzy_search_threshold"`
	MinResultsForFuzzy    int     `mapstructure:"min_results_for_fuzzy"`
	TermMinLength         int     `mapstructure:"term_min_length"`
	FunctionNameBoost     float64 `mapstructure:"function_name_boost"`
	// Semantic expansion for broader context
	EnableSemanticExpansion bool `mapstructure:"enable_semantic_expansion"`
	SemanticExpansionLimit  int  `mapstructure:"semantic_expansion_limit"`
	// Architectural search for overview questions
	EnableArchitecturalSearch bool `mapstructure:"enable_architectural_search"`
	ArchitecturalSearchLimit  int  `mapstructure:"architectural_search_limit"`
	IncludeCalledFunctions    bool `mapstructure:"include_called_functions"`
	MaxCalledFunctions        int  `mapstructure:"max_called_functions"`
	MaxTotalContextChunks     int  `mapstructure:"max_total_context_chunks"`
	// Search Type Scoring Adjustments
	ScoringAdjustments ScoringAdjustments `mapstructure:"scoring_adjustments"`
}

// AIConfig holds AI/Gemini-specific configuration
type AIConfig struct {
	Model          string  `mapstructure:"model"`
	MaxTokens      int     `mapstructure:"max_tokens"`
	Temperature    float32 `mapstructure:"temperature"`
	APIKey         string  `mapstructure:"api_key"`
	ThinkingBudget int     `mapstructure:"thinking_budget"` // 0 = disabled, -1 = dynamic, >0 = specific token count
}

// StorageConfig holds storage-specific configuration
type StorageConfig struct {
	DBPath    string `mapstructure:"db_path"`
	IndexPath string `mapstructure:"index_path"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	File   string `mapstructure:"file"`
}

// ScoringAdjustments holds scoring adjustments for different search types
type ScoringAdjustments struct {
	PhraseBoost        float64 `mapstructure:"phrase_boost"`
	TermBaseline       float64 `mapstructure:"term_baseline"`
	FuzzyPenalty       float64 `mapstructure:"fuzzy_penalty"`
	SemanticPenalty    float64 `mapstructure:"semantic_penalty"`
	ArchitecturalBoost float64 `mapstructure:"architectural_boost"`
}

// Load loads configuration from file and environment variables with the following precedence:
// 1. Environment variables (highest priority)
// 2. Configuration file (config.yaml)
// 3. Default values (lowest priority)
//
// Environment variables use the CENTIPEDE_ prefix and convert dots to underscores.
// For example: CENTIPEDE_AI_API_KEY sets ai.api_key
//
// Special handling for GEMINI_API_KEY for backward compatibility.
//
// Configuration files are always loaded from the Centipede project directory,
// while data paths are resolved relative to the current working directory.
func Load() (*Config, error) {
	var config Config

	setDefaults()
	setupEnvironmentVariables()

	execDir, err := getExecutableDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get executable directory: %w", err)
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(execDir)
	viper.AddConfigPath("$HOME/.config/centipede")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	if err := resolveDataPaths(&config); err != nil {
		return nil, fmt.Errorf("failed to resolve data paths: %w", err)
	}

	if err := validate(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

func setupEnvironmentVariables() {
	viper.AutomaticEnv()
	viper.SetEnvPrefix("CENTIPEDE")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if apiKey := os.Getenv("GEMINI_API_KEY"); apiKey != "" {
		viper.Set("ai.api_key", apiKey)
	}
}

func setDefaults() {
	viper.SetDefault("project.root_path", ".")
	viper.SetDefault("project.exclude_patterns", DefaultExcludePatterns())

	viper.SetDefault("indexing.batch_size", DefaultIndexingBatchSize)
	viper.SetDefault("indexing.max_file_size", DefaultMaxFileSize)
	viper.SetDefault("indexing.languages", SupportedLanguages())
	viper.SetDefault("indexing.workers", DefaultWorkers)

	viper.SetDefault("indexing.mapping.default_analyzer", DefaultIndexMappingDefaultAnalyzer)
	viper.SetDefault("indexing.mapping.content_field_analyzer", DefaultIndexMappingContentFieldAnalyzer)
	viper.SetDefault("indexing.mapping.func_name_field_analyzer", DefaultIndexMappingFuncNameFieldAnalyzer)
	viper.SetDefault("indexing.mapping.lang_field_analyzer", DefaultIndexMappingLangFieldAnalyzer)
	viper.SetDefault("indexing.mapping.content_field_name", DefaultIndexMappingContentFieldName)
	viper.SetDefault("indexing.mapping.func_name_field_name", DefaultIndexMappingFuncNameFieldName)
	viper.SetDefault("indexing.mapping.lang_field_name", DefaultIndexMappingLangFieldName)
	viper.SetDefault("indexing.mapping.embedding_field_name", DefaultIndexMappingEmbeddingFieldName)
	viper.SetDefault("indexing.mapping.code_chunk_doc_name", DefaultIndexMappingCodeChunkDocName)

	viper.SetDefault("search.max_results", DefaultSearchBatchSize)
	viper.SetDefault("search.similarity_threshold", DefaultSimilarityThreshold)
	viper.SetDefault("search.context_window", DefaultContextWindow)
	viper.SetDefault("search.include_locations", DefaultSearchIncludeLocations)
	viper.SetDefault("search.max_context_chunks", DefaultMaxContextChunks)
	viper.SetDefault("search.full_query_limit", DefaultFullQueryLimit)
	viper.SetDefault("search.full_query_threshold", DefaultFullQueryThreshold)
	viper.SetDefault("search.keyword_limit", DefaultKeywordLimit)
	viper.SetDefault("search.keyword_threshold", DefaultKeywordThreshold)
	viper.SetDefault("search.keyword_min_length", DefaultKeywordMinLength)
	viper.SetDefault("search.max_keywords", DefaultMaxKeywords)
	viper.SetDefault("search.fallback_limit", DefaultFallbackLimit)
	viper.SetDefault("search.fallback_threshold", DefaultFallbackThreshold)
	viper.SetDefault("search.phrase_search_threshold", DefaultPhraseSearchThreshold)
	viper.SetDefault("search.term_search_threshold", DefaultTermSearchThreshold)
	viper.SetDefault("search.fuzzy_search_threshold", DefaultFuzzySearchThreshold)
	viper.SetDefault("search.phrase_base_score", DefaultPhraseBaseScore)
	viper.SetDefault("search.term_base_score", DefaultTermBaseScore)
	viper.SetDefault("search.partial_base_score", DefaultPartialBaseScore)
	viper.SetDefault("search.function_name_boost", DefaultFunctionNameBoost)
	viper.SetDefault("search.exact_word_boost", DefaultExactWordBoost)
	viper.SetDefault("search.frequency_boost", DefaultFrequencyBoost)
	viper.SetDefault("search.existing_result_boost", DefaultExistingResultBoost)
	viper.SetDefault("search.term_min_length", DefaultTermMinLength)
	viper.SetDefault("search.min_results_for_fuzzy", DefaultMinResultsForFuzzy)
	viper.SetDefault("search.max_final_results", DefaultMaxFinalResults)
	viper.SetDefault("search.min_score_threshold", DefaultMinScoreThreshold)
	viper.SetDefault("search.include_called_functions", DefaultIncludeCalledFunctions)
	viper.SetDefault("search.max_called_functions", DefaultMaxCalledFunctions)
	viper.SetDefault("search.called_function_depth", DefaultCalledFunctionDepth)
	viper.SetDefault("search.max_total_context_chunks", DefaultMaxTotalContextChunks)
	viper.SetDefault("search.scoring_adjustments.phrase_boost", DefaultSearchScoringPhraseBoost)
	viper.SetDefault("search.scoring_adjustments.term_baseline", DefaultSearchScoringTermBaseline)
	viper.SetDefault("search.scoring_adjustments.fuzzy_penalty", DefaultSearchScoringFuzzyPenalty)
	viper.SetDefault("search.scoring_adjustments.semantic_penalty", DefaultSearchScoringSemanticPenalty)
	viper.SetDefault("search.scoring_adjustments.architectural_boost", DefaultSearchScoringArchitecturalBoost)

	viper.SetDefault("ask.max_results", DefaultAskMaxResults)
	viper.SetDefault("ask.max_final_results", DefaultAskMaxFinalResults)
	viper.SetDefault("ask.max_context_chunks", DefaultAskMaxContextChunks)
	viper.SetDefault("ask.min_score_threshold", DefaultAskMinScoreThreshold)
	viper.SetDefault("ask.phrase_search_threshold", DefaultAskPhraseSearchThreshold)
	viper.SetDefault("ask.term_search_threshold", DefaultAskTermSearchThreshold)
	viper.SetDefault("ask.fuzzy_search_threshold", DefaultAskFuzzySearchThreshold)
	viper.SetDefault("ask.min_results_for_fuzzy", DefaultAskMinResultsForFuzzy)
	viper.SetDefault("ask.term_min_length", DefaultTermMinLength)
	viper.SetDefault("ask.function_name_boost", DefaultAskFunctionNameBoost)
	viper.SetDefault("ask.enable_semantic_expansion", DefaultAskEnableSemanticExpansion)
	viper.SetDefault("ask.semantic_expansion_limit", DefaultAskSemanticExpansionLimit)

	viper.SetDefault("ask.enable_architectural_search", DefaultAskEnableArchitecturalSearch)
	viper.SetDefault("ask.architectural_search_limit", DefaultAskArchitecturalSearchLimit)

	viper.SetDefault("ask.include_called_functions", DefaultAskIncludeCalledFunctions)
	viper.SetDefault("ask.max_called_functions", DefaultAskMaxCalledFunctions)
	viper.SetDefault("ask.max_total_context_chunks", DefaultAskMaxTotalContextChunks)

	viper.SetDefault("ask.scoring_adjustments.phrase_boost", DefaultAskScoringPhraseBoost)
	viper.SetDefault("ask.scoring_adjustments.term_baseline", DefaultAskScoringTermBaseline)
	viper.SetDefault("ask.scoring_adjustments.fuzzy_penalty", DefaultAskScoringFuzzyPenalty)
	viper.SetDefault("ask.scoring_adjustments.semantic_penalty", DefaultAskScoringSemanticPenalty)
	viper.SetDefault("ask.scoring_adjustments.architectural_boost", DefaultAskScoringArchitecturalBoost)

	viper.SetDefault("ai.model", DefaultModel)
	viper.SetDefault("ai.max_tokens", DefaultMaxTokens)
	viper.SetDefault("ai.temperature", DefaultTemperature)
	viper.SetDefault("ai.thinking_budget", DefaultThinkingBudget)

	viper.SetDefault("storage.db_path", DefaultDBPath)
	viper.SetDefault("storage.index_path", DefaultIndexPath)

	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "text")
}

func validate(config *Config) error {
	if config.Project.RootPath == "" {
		config.Project.RootPath = "."
	}

	absPath, err := filepath.Abs(config.Project.RootPath)
	if err != nil {
		return fmt.Errorf("invalid project root path: %w", err)
	}
	config.Project.RootPath = absPath

	if len(config.Indexing.Languages) == 0 {
		return fmt.Errorf("at least one language must be specified")
	}

	supportedLangs := map[string]bool{"go": true, "python": true}
	for _, lang := range config.Indexing.Languages {
		if !supportedLangs[lang] {
			return fmt.Errorf("unsupported language: %s", lang)
		}
	}

	if config.AI.APIKey == "" {
		return fmt.Errorf("AI API key is required (set GEMINI_API_KEY or CENTIPEDE_AI_API_KEY)")
	}

	if err := ensureDir(filepath.Dir(config.Storage.DBPath)); err != nil {
		return fmt.Errorf("failed to create DB directory: %w", err)
	}

	if err := ensureDir(config.Storage.IndexPath); err != nil {
		return fmt.Errorf("failed to create index directory: %w", err)
	}

	return nil
}

func ensureDir(path string) error {
	return os.MkdirAll(path, 0755)
}

func getExecutableDir() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}

	realExecutable, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlinks: %w", err)
	}

	execDir := filepath.Dir(realExecutable)

	if filepath.Base(execDir) == "build" {
		return filepath.Dir(execDir), nil
	}

	return execDir, nil
}
func resolveDataPaths(config *Config) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current working directory: %w", err)
	}

	if !filepath.IsAbs(config.Storage.DBPath) {
		config.Storage.DBPath = filepath.Join(cwd, config.Storage.DBPath)
	}

	if !filepath.IsAbs(config.Storage.IndexPath) {
		config.Storage.IndexPath = filepath.Join(cwd, config.Storage.IndexPath)
	}

	if !filepath.IsAbs(config.Project.RootPath) {
		config.Project.RootPath = filepath.Join(cwd, config.Project.RootPath)
	}

	return nil
}
