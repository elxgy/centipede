package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

type SearchResult struct {
	Chunk  *types.CodeChunk
	Score  float64
	Reason string
}

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Searches the codebase for a given query",
	Long:  `Performs a full-text search over the indexed codebase and returns the most relevant code chunks.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logrus.Infof("Searching for: '%s'", query)

		services, err := InitializeServices()
		if err != nil {
			return err
		}
		defer services.Close()

		results, err := performIntelligentSearch(services.Indexer, services.Store, query, services.Config.Search)
		if err != nil {
			return fmt.Errorf("failed to perform search: %w", err)
		}

		if len(results) == 0 {
			logrus.Info("No results found.")
			return nil
		}

		logrus.Infof("Found %d matching results. Fetching details...", len(results))

		for _, result := range results {
			fmt.Printf("--------------------------------------------------\n")
			fmt.Printf("File: %s\n", result.Chunk.FilePath)
			fmt.Printf("Function: %s\n", result.Chunk.FuncName)
			fmt.Printf("Lines: %d-%d\n", result.Chunk.StartLine, result.Chunk.EndLine)
			fmt.Printf("Relevance: %.2f (%s)\n", result.Score, result.Reason)
			fmt.Printf("--------------------------------------------------\n")
			fmt.Println(result.Chunk.Content)
			fmt.Println()
		}

		return nil
	},
}

func performIntelligentSearch(idx indexer.Indexer, store storage.Storage, query string, searchCfg config.SearchConfig) ([]*SearchResult, error) {
	queryLower := strings.ToLower(query)
	queryTerms := strings.Fields(queryLower)
	allResults := make(map[string]*SearchResult)

	results1, err := performPhraseSearch(idx, store, query, queryLower, queryTerms, searchCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform phrase search: %w", err)
	}
	mergeResults(allResults, results1)

	results2, err := performTermSearch(idx, store, queryLower, queryTerms, searchCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to perform term search: %w", err)
	}
	mergeResults(allResults, results2)

	if len(allResults) < searchCfg.MinResultsForFuzzy {
		results3, err := performFuzzySearch(idx, store, query, queryLower, queryTerms, searchCfg)
		if err == nil {
			mergeResults(allResults, results3)
		}
	}

	var results []*SearchResult
	for _, result := range allResults {
		if result.Score >= searchCfg.MinScoreThreshold {
			results = append(results, result)
		}
	}

	normalizeScores(results)

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > searchCfg.MaxFinalResults {
		results = results[:searchCfg.MaxFinalResults]
	}

	return results, nil
}

func performPhraseSearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, searchCfg config.SearchConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, searchCfg.MaxResults, searchCfg.PhraseSearchThreshold)
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	scoringCfg := SearchScoringConfig{searchCfg}

	for _, chunk := range chunks {
		scoreResult := CalculateScore(chunk, query, queryLower, queryTerms, scoringCfg, true)
		finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "phrase", scoringCfg)
		reason := BuildReasonString(chunk, queryLower, queryTerms, scoreResult)

		results[chunk.ID] = &SearchResult{
			Chunk:  chunk,
			Score:  finalScore,
			Reason: reason,
		}
	}

	return results, nil
}

func performTermSearch(idx indexer.Indexer, store storage.Storage, queryLower string, queryTerms []string, searchCfg config.SearchConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	scoringCfg := SearchScoringConfig{searchCfg}

	for _, term := range queryTerms {
		if len(term) < 3 {
			continue
		}

		ids, err := idx.SearchWithLimit(term, searchCfg.MaxResults/2, searchCfg.TermSearchThreshold)
		if err != nil {
			logrus.Debugf("Search failed for term '%s': %v", term, err)
			continue
		}

		chunks, err := store.GetChunksByIDs(ids)
		if err != nil {
			continue
		}

		for _, chunk := range chunks {
			if _, exists := results[chunk.ID]; !exists {
				scoreResult := CalculateScore(chunk, "", queryLower, queryTerms, scoringCfg, false)
				finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "term", scoringCfg)
				reason := BuildReasonString(chunk, queryLower, queryTerms, scoreResult)

				results[chunk.ID] = &SearchResult{
					Chunk:  chunk,
					Score:  finalScore,
					Reason: reason,
				}
			}
		}
	}

	return results, nil
}

func performFuzzySearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, searchCfg config.SearchConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, searchCfg.MaxResults, searchCfg.FuzzySearchThreshold)
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	scoringCfg := SearchScoringConfig{searchCfg}

	for _, chunk := range chunks {
		chunkText := strings.ToLower(chunk.Content + " " + chunk.FuncName)
		hasMatch := false
		for _, term := range queryTerms {
			if len(term) >= 3 && strings.Contains(chunkText, term) {
				hasMatch = true
				break
			}
		}

		if hasMatch {
			scoreResult := CalculateScore(chunk, query, queryLower, queryTerms, scoringCfg, false)
			finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "fuzzy", scoringCfg)
			reason := "fuzzy match"

			results[chunk.ID] = &SearchResult{
				Chunk:  chunk,
				Score:  finalScore,
				Reason: reason,
			}
		}
	}

	return results, nil
}

func mergeResults(target map[string]*SearchResult, source map[string]*SearchResult) {
	for id, result := range source {
		if existing, exists := target[id]; exists {
			if result.Score > existing.Score {
				existing.Score = result.Score
				existing.Reason = result.Reason
			} else {
				if !strings.Contains(existing.Reason, result.Reason) {
					existing.Reason += " + " + result.Reason
				}
			}
		} else {
			target[id] = result
		}
	}
}

func normalizeScores(results []*SearchResult) {
	if len(results) == 0 {
		return
	}

	maxScore := 0.0
	for _, result := range results {
		if result.Score > maxScore {
			maxScore = result.Score
		}
	}

	if maxScore >= 0.95 {
		return
	}

	if maxScore > 0 {
		normalizationFactor := 1.0 / maxScore
		for _, result := range results {
			normalizedScore := result.Score * normalizationFactor
			if normalizedScore > 1.0 {
				normalizedScore = 1.0
			}
			result.Score = normalizedScore
		}
	}
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
