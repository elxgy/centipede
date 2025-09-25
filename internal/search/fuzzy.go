package search

import (
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/indexer"
	"github.com/Cabritto-Corps/centipede/internal/storage"
	"github.com/Cabritto-Corps/centipede/pkg/types"
)

func PerformFuzzySearch(idx indexer.Indexer, store storage.Storage, query, queryLower string, queryTerms []string, cfg ScoringConfig, maxResults int, termMinLength int) (map[string]*SearchResult, error) {
	results := make(map[string]*SearchResult)

	ids, err := idx.SearchWithLimit(query, maxResults, cfg.GetFuzzySearchThreshold())
	if err != nil {
		return results, err
	}

	chunks, err := store.GetChunksByIDs(ids)
	if err != nil {
		return results, err
	}

	for _, chunk := range chunks {
		if codeChunk, ok := chunk.(*types.CodeChunk); ok {
			chunkText := strings.ToLower(codeChunk.Content + " " + codeChunk.FuncName)
			hasMatch := false
			for _, term := range queryTerms {
				if len(term) >= termMinLength && strings.Contains(chunkText, term) {
					hasMatch = true
					break
				}
			}

			if hasMatch {
				scoreResult := CalculateScore(codeChunk, query, queryLower, queryTerms, cfg, false, termMinLength)
				finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "fuzzy", "function", cfg)
				reason := "fuzzy match"

				results[codeChunk.ID] = &SearchResult{
					Chunk:  codeChunk,
					Score:  finalScore,
					Reason: reason,
				}
			}
		} else if contextChunk, ok := chunk.(*types.ContextChunk); ok {
			chunkText := strings.ToLower(contextChunk.Content)
			hasMatch := false
			for _, term := range queryTerms {
				if len(term) >= termMinLength && strings.Contains(chunkText, term) {
					hasMatch = true
					break
				}
			}

			if hasMatch {
				scoreResult := CalculateContextScore(contextChunk, query, queryLower, queryTerms, cfg, false, termMinLength)
				finalScore := ApplySearchTypeAdjustment(scoreResult.TotalScore, "fuzzy", "context", cfg)
				reason := "fuzzy match in file"

				results[contextChunk.ID] = &SearchResult{
					Chunk:  contextChunk,
					Score:  finalScore,
					Reason: reason,
				}
			}
		}
	}

	return results, nil
}
