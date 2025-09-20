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
	allResults := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, searchCfg.MaxResults, searchCfg.PhraseSearchThreshold)
	if err != nil {
		return nil, fmt.Errorf("failed to perform phrase search: %w", err)
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve chunks: %w", err)
	}

	for _, chunk := range chunks {
		score := searchCfg.PhraseBaseScore
		reason := "exact phrase match"

		if strings.Contains(strings.ToLower(chunk.FuncName), queryLower) {
			score += searchCfg.FunctionNameBoost
			reason = "function name + phrase match"
		}

		allResults[chunk.ID] = &SearchResult{
			Chunk:  chunk,
			Score:  score,
			Reason: reason,
		}
	}

	terms := strings.Fields(queryLower)
	for _, term := range terms {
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
			chunkLower := strings.ToLower(chunk.Content)
			funcNameLower := strings.ToLower(chunk.FuncName)

			if existing, found := allResults[chunk.ID]; found {
				existing.Score += searchCfg.ExistingResultBoost
				if strings.Contains(funcNameLower, term) {
					existing.Score += searchCfg.FunctionNameBoost * 0.75
					existing.Reason += " + term in function"
				}
			} else {
				score := searchCfg.TermBaseScore
				reason := fmt.Sprintf("contains '%s'", term)

				if strings.Contains(funcNameLower, term) {
					score += searchCfg.FunctionNameBoost * 1.5
					reason = fmt.Sprintf("function name contains '%s'", term)
				}

				if strings.Contains(chunkLower, " "+term+" ") ||
					strings.HasPrefix(chunkLower, term+" ") ||
					strings.HasSuffix(chunkLower, " "+term) {
					score += searchCfg.ExactWordBoost
					reason += " (exact word)"
				}

				occurrences := strings.Count(chunkLower, term)
				if occurrences > 1 {
					score += float64(occurrences-1) * searchCfg.FrequencyBoost
					reason += fmt.Sprintf(" (%dx)", occurrences)
				}

				allResults[chunk.ID] = &SearchResult{
					Chunk:  chunk,
					Score:  score,
					Reason: reason,
				}
			}
		}
	}

	if len(allResults) < searchCfg.MinResultsForFuzzy {
		ids, err := idx.SearchWithLimit(query, searchCfg.MaxResults, searchCfg.FuzzySearchThreshold)
		if err == nil {
			chunks, err := store.GetChunksByIDs(ids)
			if err == nil {
				for _, chunk := range chunks {
					if _, found := allResults[chunk.ID]; !found {
						chunkLower := strings.ToLower(chunk.Content + " " + chunk.FuncName)
						hasMatch := false
						for _, term := range terms {
							if len(term) >= searchCfg.TermMinLength && strings.Contains(chunkLower, term) {
								hasMatch = true
								break
							}
						}

						if hasMatch {
							allResults[chunk.ID] = &SearchResult{
								Chunk:  chunk,
								Score:  searchCfg.PartialBaseScore,
								Reason: "partial match",
							}
						}
					}
				}
			}
		}
	}

	var results []*SearchResult
	for _, result := range allResults {
		if result.Score >= searchCfg.MinScoreThreshold {
			results = append(results, result)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > searchCfg.MaxFinalResults {
		results = results[:searchCfg.MaxFinalResults]
	}

	return results, nil
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
