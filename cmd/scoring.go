package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/pkg/types"
)

type ScoringConfig interface {
	GetFunctionNameBoost() float64
	GetMinScoreThreshold() float64
	GetPhraseSearchThreshold() float64
	GetTermSearchThreshold() float64
	GetFuzzySearchThreshold() float64
	GetScoringAdjustments() config.ScoringAdjustments
}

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

type SearchScoringConfig struct {
	config.SearchConfig
}

func (c SearchScoringConfig) GetFunctionNameBoost() float64 {
	return c.FunctionNameBoost
}

func (c SearchScoringConfig) GetMinScoreThreshold() float64 {
	return c.MinScoreThreshold
}

func (c SearchScoringConfig) GetPhraseSearchThreshold() float64 {
	return c.PhraseSearchThreshold
}

func (c SearchScoringConfig) GetTermSearchThreshold() float64 {
	return c.TermSearchThreshold
}

func (c SearchScoringConfig) GetFuzzySearchThreshold() float64 {
	return c.FuzzySearchThreshold
}

func (c SearchScoringConfig) GetScoringAdjustments() config.ScoringAdjustments {
	return c.ScoringAdjustments
}

type AskScoringConfig struct {
	config.AskConfig
}

func (c AskScoringConfig) GetFunctionNameBoost() float64 {
	return c.FunctionNameBoost
}

func (c AskScoringConfig) GetMinScoreThreshold() float64 {
	return c.MinScoreThreshold
}

func (c AskScoringConfig) GetPhraseSearchThreshold() float64 {
	return c.PhraseSearchThreshold
}

func (c AskScoringConfig) GetTermSearchThreshold() float64 {
	return c.TermSearchThreshold
}

func (c AskScoringConfig) GetFuzzySearchThreshold() float64 {
	return c.FuzzySearchThreshold
}

func (c AskScoringConfig) GetScoringAdjustments() config.ScoringAdjustments {
	return c.ScoringAdjustments
}

func CalculateScore(chunk *types.CodeChunk, originalQuery, queryLower string, queryTerms []string, cfg ScoringConfig, isPhraseMatch bool) ScoreResult {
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

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms) {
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
		if len(term) >= 3 {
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

	for _, term := range queryTerms {
		if len(term) >= 3 {
			if isExactWordMatch(chunkFullText, term) {
				result.ExactWordMatches++
			} else if strings.Contains(chunkFullText, term) {
				result.PartialMatches++
			}
		}
	}

	if len(queryTerms) > 0 {
		exactWordRatio := float64(result.ExactWordMatches) / float64(len(queryTerms))
		exactWordScore := exactWordRatio * exactWordWeight
		result.Components["exact_words"] = exactWordScore
		result.TotalScore += exactWordScore
	}

	for _, term := range queryTerms {
		if len(term) >= 3 {
			result.TermFrequency += strings.Count(chunkFullText, term)
		}
	}

	if result.TermFrequency > 0 {
		freqScore := float64(result.TermFrequency) / 10.0
		if freqScore > 1.0 {
			freqScore = 1.0
		}
		freqScore *= termFrequencyWeight
		result.Components["term_frequency"] = freqScore
		result.TotalScore += freqScore
	}

	if len(originalQuery) > 10 && result.QueryCoverage > 0.8 {
		lengthBonus := lengthBonusWeight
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

	if scoreResult.QueryCoverage > 0.8 {
		reasons = append(reasons, "high coverage")
	} else if scoreResult.QueryCoverage > 0.5 {
		reasons = append(reasons, "good coverage")
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "partial match")
	}

	return strings.Join(reasons, " + ")
}

func IsAboveThreshold(score float64, cfg ScoringConfig) bool {
	return score >= cfg.GetMinScoreThreshold()
}

func ApplySearchTypeAdjustment(score float64, searchType string, cfg ScoringConfig) float64 {
	adjustments := cfg.GetScoringAdjustments()

	switch searchType {
	case "phrase":
		return score + adjustments.PhraseBoost
	case "term":
		return score + adjustments.TermBaseline
	case "fuzzy":
		return score + adjustments.FuzzyPenalty
	case "semantic":
		return score + adjustments.SemanticPenalty
	case "architectural":
		return score + adjustments.ArchitecturalBoost
	default:
		return score
	}
}

func isExactWordMatch(text, term string) bool {
	return strings.Contains(text, " "+term+" ") ||
		strings.HasPrefix(text, term+" ") ||
		strings.HasSuffix(text, " "+term) ||
		text == term
}

func containsAnyTerm(text string, terms []string) bool {
	for _, term := range terms {
		if len(term) >= 3 && strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func CalculateQueryComplexity(query string, queryTerms []string) float64 {
	complexity := 0.0

	queryLen := len(strings.TrimSpace(query))
	if queryLen > 50 {
		complexity += 0.4
	} else if queryLen > 20 {
		complexity += 0.2
	}

	termCount := len(queryTerms)
	if termCount > 5 {
		complexity += 0.3
	} else if termCount > 3 {
		complexity += 0.2
	} else if termCount > 1 {
		complexity += 0.1
	}

	technicalPatterns := []string{"func", "class", "method", "struct", "interface", "import", "package"}
	for _, pattern := range technicalPatterns {
		if strings.Contains(strings.ToLower(query), pattern) {
			complexity += 0.1
		}
	}

	return math.Min(complexity, 1.0)
}

func ApplyQueryComplexityAdjustment(baseScore float64, searchType string, queryComplexity float64, cfg ScoringConfig) float64 {
	adjustments := cfg.GetScoringAdjustments()

	switch searchType {
	case "semantic":
		semanticAdjustment := adjustments.SemanticPenalty * (1.0 - queryComplexity*0.5)
		return baseScore + semanticAdjustment
	case "fuzzy":
		fuzzyAdjustment := adjustments.FuzzyPenalty * (1.0 + queryComplexity*0.3)
		return baseScore + fuzzyAdjustment
	case "phrase":
		return baseScore + adjustments.PhraseBoost
	case "term":
		return baseScore + adjustments.TermBaseline
	case "architectural":
		return baseScore + adjustments.ArchitecturalBoost
	default:
		return baseScore
	}
}
