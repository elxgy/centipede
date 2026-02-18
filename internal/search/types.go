package search

import (
	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/pkg/types"
)

type SearchResult struct {
	Chunk           types.Chunk
	Score           float64
	Reason          string
	AttachedContext types.Chunk
	CalledChunks    []types.Chunk
}

type EnrichmentOptions struct {
	IncludeCalledFunctions bool
	MaxCalledFunctions     int
	MaxTotalContextChunks  int
}

type ScoringConfig interface {
	GetFunctionNameBoost() float64
	GetMinScoreThreshold() float64
	GetPhraseSearchThreshold() float64
	GetTermSearchThreshold() float64
	GetFuzzySearchThreshold() float64
	GetScoringAdjustments() config.ScoringAdjustments
	GetCodeChunkWeights() config.ScoringWeights
	GetContextChunkWeights() config.ScoringWeights
	GetFrequencyNormalizationFactor() float64
	GetLengthBonusQueryThreshold() int
	GetLengthBonusCoverageThreshold() float64
}

type SearchScoringConfig struct {
	Search  config.SearchConfig
	Scoring config.ScoringConfig
}

func (c SearchScoringConfig) GetFunctionNameBoost() float64 {
	return c.Search.FunctionNameBoost
}

func (c SearchScoringConfig) GetMinScoreThreshold() float64 {
	return c.Search.MinScoreThreshold
}

func (c SearchScoringConfig) GetPhraseSearchThreshold() float64 {
	return c.Search.PhraseSearchThreshold
}

func (c SearchScoringConfig) GetTermSearchThreshold() float64 {
	return c.Search.TermSearchThreshold
}

func (c SearchScoringConfig) GetFuzzySearchThreshold() float64 {
	return c.Search.FuzzySearchThreshold
}

func (c SearchScoringConfig) GetScoringAdjustments() config.ScoringAdjustments {
	return c.Scoring.Adjustments
}

func (c SearchScoringConfig) GetCodeChunkWeights() config.ScoringWeights {
	return c.Scoring.CodeChunkWeights
}

func (c SearchScoringConfig) GetContextChunkWeights() config.ScoringWeights {
	return c.Scoring.ContextChunkWeights
}

func (c SearchScoringConfig) GetFrequencyNormalizationFactor() float64 {
	return c.Scoring.FrequencyNormalizationFactor
}

func (c SearchScoringConfig) GetLengthBonusQueryThreshold() int {
	return c.Scoring.LengthBonusQueryThreshold
}

func (c SearchScoringConfig) GetLengthBonusCoverageThreshold() float64 {
	return c.Scoring.LengthBonusCoverageThreshold
}

type AskScoringConfig struct {
	Ask     config.AskConfig
	Scoring config.ScoringConfig
}

func (c AskScoringConfig) GetFunctionNameBoost() float64 {
	return c.Ask.FunctionNameBoost
}

func (c AskScoringConfig) GetMinScoreThreshold() float64 {
	return c.Ask.MinScoreThreshold
}

func (c AskScoringConfig) GetPhraseSearchThreshold() float64 {
	return c.Ask.PhraseSearchThreshold
}

func (c AskScoringConfig) GetTermSearchThreshold() float64 {
	return c.Ask.TermSearchThreshold
}

func (c AskScoringConfig) GetFuzzySearchThreshold() float64 {
	return c.Ask.FuzzySearchThreshold
}

func (c AskScoringConfig) GetScoringAdjustments() config.ScoringAdjustments {
	return c.Scoring.Adjustments
}

func (c AskScoringConfig) GetCodeChunkWeights() config.ScoringWeights {
	return c.Scoring.CodeChunkWeights
}

func (c AskScoringConfig) GetContextChunkWeights() config.ScoringWeights {
	return c.Scoring.ContextChunkWeights
}

func (c AskScoringConfig) GetFrequencyNormalizationFactor() float64 {
	return c.Scoring.FrequencyNormalizationFactor
}

func (c AskScoringConfig) GetLengthBonusQueryThreshold() int {
	return c.Scoring.LengthBonusQueryThreshold
}

func (c AskScoringConfig) GetLengthBonusCoverageThreshold() float64 {
	return c.Scoring.LengthBonusCoverageThreshold
}
