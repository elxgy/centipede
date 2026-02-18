package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Project  ProjectConfig  `mapstructure:"project"`
	Indexing IndexingConfig `mapstructure:"indexing"`
	Scoring  ScoringConfig  `mapstructure:"scoring"`
	Search   SearchConfig   `mapstructure:"search"`
	Ask      AskConfig      `mapstructure:"ask"`
	AI       AIConfig       `mapstructure:"ai"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Logging  LoggingConfig  `mapstructure:"logging"`
}

type ProjectConfig struct {
	RootPath        string   `mapstructure:"root_path"`
	ExcludePatterns []string `mapstructure:"exclude_patterns"`
}

type IndexingConfig struct {
	BatchSize   int                `mapstructure:"batch_size"`
	MaxFileSize int64              `mapstructure:"max_file_size"`
	Languages   []string           `mapstructure:"languages"`
	Workers     int                `mapstructure:"workers"`
	Mapping     IndexMappingConfig `mapstructure:"mapping"`
}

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

type ScoringConfig struct {
	Adjustments                  ScoringAdjustments `mapstructure:"adjustments"`
	CodeChunkWeights             ScoringWeights     `mapstructure:"code_chunk_weights"`
	ContextChunkWeights          ScoringWeights     `mapstructure:"context_chunk_weights"`
	FrequencyNormalizationFactor float64            `mapstructure:"frequency_normalization_factor"`
	LengthBonusQueryThreshold    int                `mapstructure:"length_bonus_query_threshold"`
	LengthBonusCoverageThreshold float64            `mapstructure:"length_bonus_coverage_threshold"`
}

type SearchConfig struct {
	MaxResults             int     `mapstructure:"max_results"`
	IncludeLocations       bool    `mapstructure:"include_locations"`
	PhraseSearchThreshold  float64 `mapstructure:"phrase_search_threshold"`
	TermSearchThreshold    float64 `mapstructure:"term_search_threshold"`
	FuzzySearchThreshold   float64 `mapstructure:"fuzzy_search_threshold"`
	FunctionNameBoost      float64 `mapstructure:"function_name_boost"`
	TermMinLength          int     `mapstructure:"term_min_length"`
	MinResultsForFuzzy     int     `mapstructure:"min_results_for_fuzzy"`
	MaxFinalResults        int     `mapstructure:"max_final_results"`
	MinScoreThreshold      float64 `mapstructure:"min_score_threshold"`
	IncludeCalledFunctions bool    `mapstructure:"include_called_functions"`
	MaxCalledFunctions     int     `mapstructure:"max_called_functions"`
	MaxTotalContextChunks  int     `mapstructure:"max_total_context_chunks"`
}

type AskConfig struct {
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
	EnableSemanticExpansion   bool `mapstructure:"enable_semantic_expansion"`
	SemanticExpansionLimit    int  `mapstructure:"semantic_expansion_limit"`
	EnableArchitecturalSearch bool `mapstructure:"enable_architectural_search"`
	ArchitecturalSearchLimit  int  `mapstructure:"architectural_search_limit"`
	IncludeCalledFunctions    bool `mapstructure:"include_called_functions"`
	MaxCalledFunctions        int  `mapstructure:"max_called_functions"`
	MaxTotalContextChunks     int  `mapstructure:"max_total_context_chunks"`
}

type AIConfig struct {
	Model          string  `mapstructure:"model"`
	MaxTokens      int     `mapstructure:"max_tokens"`
	Temperature    float32 `mapstructure:"temperature"`
	APIKey         string  `mapstructure:"api_key"`
	ThinkingBudget int     `mapstructure:"thinking_budget"`
}

type StorageConfig struct {
	DBPath    string `mapstructure:"db_path"`
	IndexPath string `mapstructure:"index_path"`
}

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
	ContextPenalty     float64 `mapstructure:"context_penalty"`
}

type ScoringWeights struct {
	PhraseMatch   float64 `mapstructure:"phrase_match"`
	QueryCoverage float64 `mapstructure:"query_coverage"`
	ExactWord     float64 `mapstructure:"exact_word"`
	TermFrequency float64 `mapstructure:"term_frequency"`
	LengthBonus   float64 `mapstructure:"length_bonus"`
}

// Load loads configuration from file and environment variables with the following precedence:
// 1. Environment variables (highest priority)
// 2. Configuration file (config.yaml)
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

	supportedLangs := make(map[string]bool)
	for _, lang := range []string{"go", "python", "general"} {
		supportedLangs[lang] = true
	}
	for _, lang := range config.Indexing.Languages {
		if !supportedLangs[lang] {
			return fmt.Errorf("unsupported language: %s (supported: go, python, general)", lang)
		}
	}

	if config.AI.APIKey == "" {
		return fmt.Errorf("AI API key is required (set GEMINI_API_KEY or CENTIPEDE_AI_API_KEY)")
	}

	if err := os.MkdirAll(filepath.Dir(config.Storage.DBPath), 0755); err != nil {
		return fmt.Errorf("failed to create DB directory: %w", err)
	}

	if err := os.MkdirAll(config.Storage.IndexPath, 0755); err != nil {
		return fmt.Errorf("failed to create index directory: %w", err)
	}

	return nil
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
