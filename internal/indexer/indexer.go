package indexer

import "github.com/Cabritto-Corps/centipede/pkg/types"

type Indexer interface {
	IndexChunks(chunks []*types.CodeChunk) error
	Search(query string) ([]string, error)
	DeleteChunks(chunkIDs []string) error
	Close() error
}
