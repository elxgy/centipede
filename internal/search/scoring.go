package search

import (
	"fmt"
	"strings"

	"github.com/elxgy/centipede/pkg/types"
)

const highCoverageThreshold = 0.8
const goodCoverageThreshold = 0.5

type ScoreResult struct {
	TotalScore           float64
	FunctionNameMatch    bool
	FunctionNamePrefix   bool
	DocStringMatch       bool
	ExactPhraseMatch     bool
	ExactWordMatches     int
	PartialMatches       int
	TermFrequency        int
	QueryCoverage        float64
	Components           map[string]float64
}

func CalculateScore(chunk *types.CodeChunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool, termMinLength int) ScoreResult {
	chunkContent := strings.ToLower(chunk.Content)
	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkDocString := strings.ToLower(chunk.DocString)
	chunkSignature := strings.ToLower(chunk.Signature)
	chunkPackage := strings.ToLower(chunk.Package)
	chunkFullText := chunkContent + " " + chunkFuncName + " " + chunkDocString + " " + chunkSignature + " " + chunkPackage

	result := ScoreResult{
		Components: make(map[string]float64),
	}

	weights := cfg.GetCodeChunkWeights()

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms, termMinLength) {
		result.FunctionNameMatch = true
		functionScore := cfg.GetFunctionNameBoost()
		result.Components["function_name"] = functionScore
		result.TotalScore += functionScore
	}
	if len(queryTerms) == 1 && strings.HasPrefix(chunkFuncName, queryLower) {
		result.FunctionNamePrefix = true
		prefixBoost := cfg.GetFunctionNameBoost() * 0.5
		result.Components["function_name_prefix"] = prefixBoost
		result.TotalScore += prefixBoost
	}

	if (chunkDocString != "" && (strings.Contains(chunkDocString, queryLower) || containsAnyTerm(chunkDocString, queryTerms, termMinLength))) ||
		(chunkSignature != "" && (strings.Contains(chunkSignature, queryLower) || containsAnyTerm(chunkSignature, queryTerms, termMinLength))) {
		result.DocStringMatch = true
		docStringBoost := cfg.GetFunctionNameBoost() * 0.4
		result.Components["docstring_signature"] = docStringBoost
		result.TotalScore += docStringBoost
	}

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkFullText, queryLower) {
		result.ExactPhraseMatch = true
		phraseScore := weights.PhraseMatch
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
		coverageScore := result.QueryCoverage * weights.QueryCoverage
		result.Components["query_coverage"] = coverageScore
		result.TotalScore += coverageScore
	}

	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			if isExactWordMatch(chunkFullText, term) {
				result.ExactWordMatches++
			} else if strings.Contains(chunkFullText, term) {
				result.PartialMatches++
			}
		}
	}

	if len(queryTerms) > 0 {
		exactWordRatio := float64(result.ExactWordMatches) / float64(len(queryTerms))
		exactWordScore := exactWordRatio * weights.ExactWord
		result.Components["exact_words"] = exactWordScore
		result.TotalScore += exactWordScore
	}

	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			result.TermFrequency += strings.Count(chunkFullText, term)
		}
	}

	if result.TermFrequency > 0 {
		freqScore := float64(result.TermFrequency) / cfg.GetFrequencyNormalizationFactor()
		if freqScore > 1.0 {
			freqScore = 1.0
		}
		freqScore *= weights.TermFrequency
		result.Components["term_frequency"] = freqScore
		result.TotalScore += freqScore
	}

	if len(originalQuery) > cfg.GetLengthBonusQueryThreshold() && result.QueryCoverage > cfg.GetLengthBonusCoverageThreshold() {
		lengthBonus := weights.LengthBonus
		result.Components["length_bonus"] = lengthBonus
		result.TotalScore += lengthBonus
	}

	if result.TotalScore > 1.0 {
		result.TotalScore = 1.0
	}

	return result
}

func BuildReasonString(chunk *types.CodeChunk, queryLower string, queryTerms []string, scoreResult ScoreResult) string {
	var reasons []string

	if scoreResult.FunctionNameMatch {
		reasons = append(reasons, "function name match")
	}
	if scoreResult.FunctionNamePrefix {
		reasons = append(reasons, "function name prefix")
	}
	if scoreResult.DocStringMatch {
		reasons = append(reasons, "docstring/signature match")
	}

	if scoreResult.ExactPhraseMatch {
		reasons = append(reasons, "exact phrase")
	}

	if scoreResult.ExactWordMatches > 0 {
		if scoreResult.ExactWordMatches == 1 {
			reasons = append(reasons, "exact word match")
		} else {
			reasons = append(reasons, fmt.Sprintf("%d exact words", scoreResult.ExactWordMatches))
		}
	}

	if scoreResult.TermFrequency > scoreResult.ExactWordMatches {
		reasons = append(reasons, fmt.Sprintf("%d term occurrences", scoreResult.TermFrequency))
	}

	if scoreResult.QueryCoverage > highCoverageThreshold {
		reasons = append(reasons, "high coverage")
	} else if scoreResult.QueryCoverage > goodCoverageThreshold {
		reasons = append(reasons, "good coverage")
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "partial match")
	}

	return strings.Join(reasons, " + ")
}

func ApplySearchTypeAdjustment(score float64, searchType, chunkType string, cfg ScoringConfig) float64 {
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

	if chunkType == "context" {
		adjustedScore += adjustments.ContextPenalty
	}

	if adjustedScore > 1.0 {
		adjustedScore = 1.0
	} else if adjustedScore < 0 {
		adjustedScore = 0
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

func CalculateContextScore(chunk *types.ContextChunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool, termMinLength int) ScoreResult {
	chunkContent := strings.ToLower(chunk.Content)

	result := ScoreResult{
		Components: make(map[string]float64),
	}

	weights := cfg.GetContextChunkWeights()

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkContent, queryLower) {
		result.ExactPhraseMatch = true
		phraseScore := weights.PhraseMatch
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
		coverageScore := result.QueryCoverage * weights.QueryCoverage
		result.Components["query_coverage"] = coverageScore
		result.TotalScore += coverageScore
	}

	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			if isExactWordMatch(chunkContent, term) {
				result.ExactWordMatches++
			}
		}
	}

	if len(queryTerms) > 0 {
		exactWordRatio := float64(result.ExactWordMatches) / float64(len(queryTerms))
		exactWordScore := exactWordRatio * weights.ExactWord
		result.Components["exact_words"] = exactWordScore
		result.TotalScore += exactWordScore
	}

	for _, term := range queryTerms {
		if len(term) >= termMinLength {
			result.TermFrequency += strings.Count(chunkContent, term)
		}
	}

	if result.TermFrequency > 0 {
		freqScore := float64(result.TermFrequency) / cfg.GetFrequencyNormalizationFactor()
		if freqScore > 1.0 {
			freqScore = 1.0
		}
		freqScore *= weights.TermFrequency
		result.Components["term_frequency"] = freqScore
		result.TotalScore += freqScore
	}

	if result.TotalScore > 1.0 {
		result.TotalScore = 1.0
	}

	return result
}

func BuildContextReasonString(scoreResult ScoreResult) string {
	var reasons []string

	if scoreResult.ExactPhraseMatch {
		reasons = append(reasons, "exact phrase in file")
	}

	if scoreResult.ExactWordMatches > 0 {
		reasons = append(reasons, fmt.Sprintf("%d exact words in file", scoreResult.ExactWordMatches))
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "match in file context")
	}

	return strings.Join(reasons, " + ")
}
