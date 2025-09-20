package indexer

import "github.com/Cabritto-Corps/centipede/pkg/types"

type Indexer interface {
	IndexChunks(chunks []*types.CodeChunk) error
	SearchWithLimit(query string, limit int, minScore float64) ([]string, error)
	DeleteChunks(chunkIDs []string) error
	Close() error
}
