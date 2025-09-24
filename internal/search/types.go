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
	GetContextChunkBoost() float64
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

func (c SearchScoringConfig) GetContextChunkBoost() float64 {
	return c.ContextChunkBoost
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

func (c AskScoringConfig) GetContextChunkBoost() float64 {
	return c.ContextChunkBoost
}
