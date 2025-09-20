package config

// Defaults provides default configuration values and constants
const (
	// Default file sizes
	DefaultMaxFileSize = 1 * 1024 * 1024 // 1MB

	// Default batch sizes
	DefaultIndexingBatchSize = 100
	DefaultSearchBatchSize   = 50

	// Default workers
	DefaultWorkers = 4

	// Default thresholds
	DefaultSimilarityThreshold = 0.7
	DefaultContextWindow       = 10

	// Default AI settings
	DefaultModel          = "gemini-2.5-flash"
	DefaultMaxTokens      = 32000
	DefaultTemperature    = 0.1
	DefaultThinkingBudget = 0 // Disable thinking by default for faster responses

	// Default paths
	DefaultDBPath    = "./data/centipede.db"
	DefaultIndexPath = "./data/index"

	// Version
	Version = "0.1.0"
)

// SupportedLanguages returns the list of supported programming languages
func SupportedLanguages() []string {
	return []string{"go", "python"}
}

// DefaultExcludePatterns returns the default patterns to exclude during indexing
func DefaultExcludePatterns() []string {
	return []string{
		"vendor/*",
		"*.test",
		".git/*",
		"node_modules/*",
		"__pycache__/*",
		"*.pyc",
		".pytest_cache/*",
		"*.so",
		"*.dll",
		"*.exe",
		"build/*",
		"dist/*",
		".venv/*",
		"venv/*",
	}
}

// LanguageExtensions maps file extensions to programming languages
func LanguageExtensions() map[string]string {
	return map[string]string{
		".go": "go",
		".py": "python",
	}
}

// GetLanguageFromExtension returns the programming language for a given file extension
func GetLanguageFromExtension(ext string) (string, bool) {
	lang, ok := LanguageExtensions()[ext]
	return lang, ok
}
