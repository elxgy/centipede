package search

import (
	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/pkg/types"
)

type SearchResult struct {
	Chunk           types.Chunk
	Score           float64
	Reason          string
	AttachedContext types.Chunk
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

func (c SearchScoringConfig) GetCodeChunkWeights() config.ScoringWeights {
	return c.CodeChunkWeights
}

func (c SearchScoringConfig) GetContextChunkWeights() config.ScoringWeights {
	return c.ContextChunkWeights
}

func (c SearchScoringConfig) GetFrequencyNormalizationFactor() float64 {
	return c.FrequencyNormalizationFactor
}

func (c SearchScoringConfig) GetLengthBonusQueryThreshold() int {
	return c.LengthBonusQueryThreshold
}

func (c SearchScoringConfig) GetLengthBonusCoverageThreshold() float64 {
	return c.LengthBonusCoverageThreshold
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

func (c AskScoringConfig) GetCodeChunkWeights() config.ScoringWeights {
	return c.CodeChunkWeights
}

func (c AskScoringConfig) GetContextChunkWeights() config.ScoringWeights {
	return c.ContextChunkWeights
}

func (c AskScoringConfig) GetFrequencyNormalizationFactor() float64 {
	return c.FrequencyNormalizationFactor
}

func (c AskScoringConfig) GetLengthBonusQueryThreshold() int {
	return c.LengthBonusQueryThreshold
}

func (c AskScoringConfig) GetLengthBonusCoverageThreshold() float64 {
	return c.LengthBonusCoverageThreshold
}