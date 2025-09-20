package main

import (
	"fmt"
	"math"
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
	Chunk        *types.CodeChunk
	Score        float64
	Reason       string
	MatchDetails MatchDetails
}

type MatchDetails struct {
	TotalScore        float64
	FunctionNameMatch bool
	ExactPhraseMatch  bool
	ExactWordMatches  int
	PartialMatches    int
	TermFrequency     int
	QueryCoverage     float64
	BleveScore        float64
}

var searchCmd = &cobra.Command{
	Use:   "search [query]",
	Short: "Searches the codebase for a given query",
	Long:  `Performs a full-text search over the indexed codebase and returns the most relevant code chunks.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		logrus.Infof("Searching for: '%s'", query)

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}

		if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
			logrus.SetLevel(level)
		}

		store, err := storage.CreateSQLiteStore(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize storage: %w", err)
		}
		defer store.Close()

		idx, err := indexer.CreateBleveIndexer(cfg)
		if err != nil {
			return fmt.Errorf("failed to initialize search indexer: %w", err)
		}
		defer idx.Close()

		results, err := performIntelligentSearch(idx, store, query, cfg.Search)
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

	for _, chunk := range chunks {
		score := calculateAdvancedScore(chunk, query, queryLower, queryTerms, searchCfg, true)
		reason := buildReasonString(chunk, queryLower, queryTerms, true)

		results[chunk.ID] = &SearchResult{
			Chunk:        chunk,
			Score:        score.TotalScore,
			Reason:       reason,
			MatchDetails: score,
		}
	}

	return results, nil
}

func performTermSearch(idx indexer.Indexer, store storage.Storage, queryLower string, queryTerms []string, searchCfg config.SearchConfig) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	for _, term := range queryTerms {
		if len(term) < searchCfg.TermMinLength {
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
				score := calculateAdvancedScore(chunk, "", queryLower, queryTerms, searchCfg, false)
				reason := buildReasonString(chunk, queryLower, queryTerms, false)

				results[chunk.ID] = &SearchResult{
					Chunk:        chunk,
					Score:        score.TotalScore,
					Reason:       reason,
					MatchDetails: score,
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

	for _, chunk := range chunks {
		chunkText := strings.ToLower(chunk.Content + " " + chunk.FuncName)
		hasMatch := false
		for _, term := range queryTerms {
			if len(term) >= searchCfg.TermMinLength && strings.Contains(chunkText, term) {
				hasMatch = true
				break
			}
		}

		if hasMatch {
			score := calculateAdvancedScore(chunk, query, queryLower, queryTerms, searchCfg, false)
			score.TotalScore *= 0.7
			reason := "fuzzy match"

			results[chunk.ID] = &SearchResult{
				Chunk:        chunk,
				Score:        score.TotalScore,
				Reason:       reason,
				MatchDetails: score,
			}
		}
	}

	return results, nil
}

func calculateAdvancedScore(chunk *types.CodeChunk, originalQuery, queryLower string, queryTerms []string, searchCfg config.SearchConfig, isPhraseMatch bool) MatchDetails {
	chunkContent := strings.ToLower(chunk.Content)
	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkFullText := chunkContent + " " + chunkFuncName

	details := MatchDetails{}

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms) {
		details.FunctionNameMatch = true
	}

	if isPhraseMatch && originalQuery != "" && strings.Contains(chunkFullText, queryLower) {
		details.ExactPhraseMatch = true
	}

	for _, term := range queryTerms {
		if len(term) >= 3 {
			if isExactWordMatch(chunkFullText, term) {
				details.ExactWordMatches++
			} else if strings.Contains(chunkFullText, term) {
				details.PartialMatches++
			}
		}
	}

	for _, term := range queryTerms {
		if len(term) >= 3 {
			details.TermFrequency += strings.Count(chunkFullText, term)
		}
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
		details.QueryCoverage = float64(foundTerms) / float64(validTerms)
	}

	score := 0.0

	if details.FunctionNameMatch {
		score += 0.40
	}

	if details.ExactPhraseMatch {
		score += 0.25
	}

	score += details.QueryCoverage * 0.20

	exactWordScore := math.Min(float64(details.ExactWordMatches)/float64(len(queryTerms)), 1.0)
	score += exactWordScore * 0.10

	frequencyScore := math.Min(float64(details.TermFrequency)/10.0, 1.0)
	score += frequencyScore * 0.05

	score = math.Min(score, 1.0)

	details.TotalScore = score
	return details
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

func buildReasonString(chunk *types.CodeChunk, queryLower string, queryTerms []string, isPhraseMatch bool) string {
	var reasons []string

	chunkFuncName := strings.ToLower(chunk.FuncName)
	chunkFullText := strings.ToLower(chunk.Content + " " + chunkFuncName)

	if strings.Contains(chunkFuncName, queryLower) || containsAnyTerm(chunkFuncName, queryTerms) {
		reasons = append(reasons, "function name match")
	}

	if isPhraseMatch && strings.Contains(chunkFullText, queryLower) {
		reasons = append(reasons, "exact phrase")
	}

	exactMatches := 0
	for _, term := range queryTerms {
		if len(term) >= 3 && isExactWordMatch(chunkFullText, term) {
			exactMatches++
		}
	}

	if exactMatches > 0 {
		if exactMatches == 1 {
			reasons = append(reasons, "exact word match")
		} else {
			reasons = append(reasons, fmt.Sprintf("%d exact words", exactMatches))
		}
	}

	termCount := 0
	for _, term := range queryTerms {
		if len(term) >= 3 {
			termCount += strings.Count(chunkFullText, term)
		}
	}

	if termCount > exactMatches {
		reasons = append(reasons, fmt.Sprintf("%d term occurrences", termCount))
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "partial match")
	}

	return strings.Join(reasons, " + ")
}

func mergeResults(target map[string]*SearchResult, source map[string]*SearchResult) {
	for id, result := range source {
		if existing, exists := target[id]; exists {
			if result.Score > existing.Score {
				existing.Score = result.Score
				existing.Reason = result.Reason
				existing.MatchDetails = result.MatchDetails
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
			result.Score = math.Min(result.Score*normalizationFactor, 1.0)
		}
	}
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
