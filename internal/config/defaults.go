package config

const (
	// Default file sizes
	DefaultMaxFileSize = 1 * 1024 * 1024 // 1MB

	// Default batch sizes
	DefaultIndexingBatchSize = 100
	DefaultSearchBatchSize   = 50

	// Default workers
	DefaultWorkers = 4

	// Default thresholds
	DefaultSimilarityThreshold = 0.8
	DefaultContextWindow       = 10

	// Default search settings
	DefaultSearchIncludeLocations = false

	// Default AI Context Search settings
	DefaultMaxContextChunks   = 4
	DefaultFullQueryLimit     = 8
	DefaultFullQueryThreshold = 0.2
	DefaultKeywordLimit       = 3
	DefaultKeywordThreshold   = 0.15
	DefaultKeywordMinLength   = 4
	DefaultMaxKeywords        = 4
	DefaultFallbackLimit      = 2
	DefaultFallbackThreshold  = 0.1

	// Default Intelligent Search settings
	DefaultPhraseSearchThreshold = 0.3
	DefaultTermSearchThreshold   = 0.15
	DefaultFuzzySearchThreshold  = 0.05
	DefaultPhraseBaseScore       = 0.8
	DefaultTermBaseScore         = 0.4
	DefaultPartialBaseScore      = 0.2
	DefaultFunctionNameBoost     = 0.2
	DefaultExactWordBoost        = 0.2
	DefaultFrequencyBoost        = 0.1
	DefaultExistingResultBoost   = 0.1
	DefaultTermMinLength         = 3
	DefaultMinResultsForFuzzy    = 5
	DefaultMaxFinalResults       = 3
	DefaultMinScoreThreshold     = 0.2

	// Default Context Enhancement settings
	DefaultIncludeCalledFunctions = true
	DefaultMaxCalledFunctions     = 3
	DefaultCalledFunctionDepth    = 1
	DefaultMaxTotalContextChunks  = 8

	// Default Ask Command settings
	DefaultAskMaxResults              = 45
	DefaultAskMaxFinalResults         = 12
	DefaultAskMaxContextChunks        = 36
	DefaultAskMinScoreThreshold       = 0.08
	DefaultAskPhraseSearchThreshold   = 0.18
	DefaultAskTermSearchThreshold     = 0.09
	DefaultAskFuzzySearchThreshold    = 0.03
	DefaultAskMinResultsForFuzzy      = 2
	DefaultAskFunctionNameBoost       = 0.3
	DefaultAskEnableSemanticExpansion = true
	DefaultAskSemanticExpansionLimit  = 6

	DefaultAskEnableArchitecturalSearch = true
	DefaultAskArchitecturalSearchLimit  = 4

	DefaultAskIncludeCalledFunctions = true
	DefaultAskMaxCalledFunctions     = 10
	DefaultAskMaxTotalContextChunks  = 15

	// Default Scoring Adjustments for Search
	DefaultSearchScoringPhraseBoost        = 0.1
	DefaultSearchScoringTermBaseline       = 0.0
	DefaultSearchScoringFuzzyPenalty       = -0.05
	DefaultSearchScoringSemanticPenalty    = -0.02
	DefaultSearchScoringArchitecturalBoost = 0.15

	// Default Scoring Adjustments for Ask
	DefaultAskScoringPhraseBoost        = 0.1
	DefaultAskScoringTermBaseline       = 0.0
	DefaultAskScoringFuzzyPenalty       = -0.05
	DefaultAskScoringSemanticPenalty    = -0.02
	DefaultAskScoringArchitecturalBoost = 0.15

	// Default Index Mapping settings
	DefaultIndexMappingDefaultAnalyzer       = "en"
	DefaultIndexMappingContentFieldAnalyzer  = "en"
	DefaultIndexMappingFuncNameFieldAnalyzer = "keyword"
	DefaultIndexMappingLangFieldAnalyzer     = "keyword"
	DefaultIndexMappingContentFieldName      = "content"
	DefaultIndexMappingFuncNameFieldName     = "funcname"
	DefaultIndexMappingLangFieldName         = "language"
	DefaultIndexMappingEmbeddingFieldName    = "embedding"
	DefaultIndexMappingCodeChunkDocName      = "CodeChunk"

	// Default AI settings
	DefaultModel          = "gemini-2.5-flash"
	DefaultMaxTokens      = 4000
	DefaultTemperature    = 0.05
	DefaultThinkingBudget = 0

	// Default paths
	DefaultDBPath    = "./data/centipede.db"
	DefaultIndexPath = "./data/index"

	// Version
	Version = "0.1.0"
)

func SupportedLanguages() []string {
	return []string{"go", "python"}
}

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

func LanguageExtensions() map[string]string {
	return map[string]string{
		".go": "go",
		".py": "python",
	}
}

func GetLanguageFromExtension(ext string) (string, bool) {
	lang, ok := LanguageExtensions()[ext]
	return lang, ok
}
