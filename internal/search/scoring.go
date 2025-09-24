package search

import (
	"strings"

	"github.com/Cabritto-Corps/centipede/pkg/types"
)

type ScoreResult struct {
	TotalScore        float64
	FunctionNameMatch bool
	ExactPhraseMatch  bool
	ExactWordMatches  int
	PartialMatches    int
	TermFrequency     int
	QueryCoverage     float64
	Components        map[string]float64
}

func CalculateScore(chunk types.Chunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool, termMinLength int) ScoreResult {
	switch c := chunk.(type) {
	case *types.CodeChunk:
		return calculateCodeChunkScore(c, originalQuery, queryLower, queryTerms, cfg, isPhraseMatch, termMinLength)
	case *types.ContextChunk:
		return calculateContextChunkScore(c, originalQuery, queryLower, queryTerms, cfg, isPhraseMatch, termMinLength)
	}
	return ScoreResult{}
}

func calculateCodeChunkScore(chunk *types.CodeChunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool, termMinLength int) ScoreResult {
	chunkContent := strings.ToLower(chunk.Content)
	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkFullText := chunkContent + " " + chunkFuncName

	result := ScoreResult{
		Components: make(map[string]float64),
	}

	const (
		phraseMatchWeight   = 0.40
		queryCoverageWeight = 0.25
		exactWordWeight     = 0.20
		termFrequencyWeight = 0.10
		lengthBonusWeight   = 0.05
	)

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms, termMinLength) {
		result.FunctionNameMatch = true
		functionScore := cfg.GetFunctionNameBoost()
		result.Components["function_name"] = functionScore
		result.TotalScore += functionScore
	}

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkFullText, queryLower) {
		result.ExactPhraseMatch = true
		phraseScore := phraseMatchWeight
		result.Components["exact_phrase"] = phraseScore
		result.TotalScore += phraseScore
	}

	validTerms := 0
	foundTerms := 0
	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			validTerms++
			if strings.Contains(chunkFullText, term) {
				foundTerms++
			}
		}
	}

	if validTerms > 0 {
		result.QueryCoverage = float64(foundTerms) / float64(validTerms)
		coverageScore := result.QueryCoverage * queryCoverageWeight
		result.Components["query_coverage"] = coverageScore
		result.TotalScore += coverageScore
	}


	if result.TotalScore > 1.0 {
		result.TotalScore = 1.0
	}

	return result
}

func calculateContextChunkScore(chunk *types.ContextChunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool, termMinLength int) ScoreResult {
	chunkContent := strings.ToLower(chunk.Content)
	result := ScoreResult{
		Components: make(map[string]float64),
	}

	const (
		phraseMatchWeight   = 0.50
		queryCoverageWeight = 0.50
	)

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkContent, queryLower) {
		result.ExactPhraseMatch = true
		phraseScore := phraseMatchWeight
		result.Components["exact_phrase"] = phraseScore
		result.TotalScore += phraseScore
	}

	validTerms := 0
	foundTerms := 0
	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			validTerms++
			if strings.Contains(chunkContent, term) {
				foundTerms++
			}
		}
	}

	if validTerms > 0 {
		result.QueryCoverage = float64(foundTerms) / float64(validTerms)
		coverageScore := result.QueryCoverage * queryCoverageWeight
		result.Components["query_coverage"] = coverageScore
		result.TotalScore += coverageScore
	}

	result.TotalScore *= cfg.GetContextChunkBoost()

	if result.TotalScore > 1.0 {
		result.TotalScore = 1.0
	}

	return result
}

func BuildReasonString(chunk types.Chunk, queryLower string, queryTerms []string, scoreResult ScoreResult) string {
	switch chunk.(type) {
	case *types.CodeChunk:
		var reasons []string
		if scoreResult.FunctionNameMatch {
			reasons = append(reasons, "function name match")
		}
		if scoreResult.ExactPhraseMatch {
			reasons = append(reasons, "exact phrase")
		}
		if scoreResult.QueryCoverage > 0.8 {
			reasons = append(reasons, "high coverage")
		} else if scoreResult.QueryCoverage > 0.5 {
			reasons = append(reasons, "good coverage")
		}
		if len(reasons) == 0 {
			return "partial match"
		}
		return strings.Join(reasons, " + ")
	case *types.ContextChunk:
		return "file context match"
	}
	return "match"
}

func ApplySearchTypeAdjustment(score float64, searchType string, cfg ScoringConfig) float64 {
	adjustments := cfg.GetScoringAdjustments()

	var adjustedScore float64
	switch searchType {
	case "phrase":
		adjustedScore = score + adjustments.PhraseBoost
	case "term":
		adjustedScore = score + adjustments.TermBaseline
	case "fuzzy":
		adjustedScore = score + adjustments.FuzzyPenalty
	case "semantic":
		adjustedScore = score + adjustments.SemanticPenalty
	case "architectural":
		adjustedScore = score + adjustments.ArchitecturalBoost
	default:
		adjustedScore = score
	}

	if adjustedScore > 1.0 {
		adjustedScore = 1.0
	}

	return adjustedScore
}

func isExactWordMatch(text, term string) bool {
	return strings.Contains(text, " "+term+" ") ||
		strings.HasPrefix(text, term+" ") ||
		strings.HasSuffix(text, " "+term) ||
		text == term
}

func containsAnyTerm(text string, terms []string, termMinLength int) bool {
	for _, term := range terms {
		if len(term) >= termMinLength && strings.Contains(text, term) {
			return true
		}
	}
	return false
}