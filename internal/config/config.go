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
	BatchSize   int      `mapstructure:"batch_size"`
	MaxFileSize int64    `mapstructure:"max_file_size"`
	Languages   []string `mapstructure:"languages"`
	Workers     int      `mapstructure:"workers"`
}

// SearchConfig holds search-specific configuration
type SearchConfig struct {
	MaxResults          int     `mapstructure:"max_results"`
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	ContextWindow       int     `mapstructure:"context_window"`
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

// Load loads configuration from file and environment variables with the following precedence:
// 1. Environment variables (highest priority)
// 2. Configuration file (config.yaml)
// 3. Default values (lowest priority)
//
// Environment variables use the CENTIPEDE_ prefix and convert dots to underscores.
// For example: CENTIPEDE_AI_API_KEY sets ai.api_key
//
// Special handling for GEMINI_API_KEY for backward compatibility.
func Load() (*Config, error) {
	var config Config

	setDefaults()
	setupEnvironmentVariables()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.config/centipede")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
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

	viper.SetDefault("search.max_results", DefaultSearchBatchSize)
	viper.SetDefault("search.similarity_threshold", DefaultSimilarityThreshold)
	viper.SetDefault("search.context_window", DefaultContextWindow)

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
