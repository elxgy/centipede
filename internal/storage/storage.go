package storage

import "github.com/elxgy/centipede/pkg/types"

type IndexingStats struct {
	FileCount       int64
	CodeChunkCount  int64
	ContextChunkCount int64
}

type Storage interface {
	StoreChunks(chunks []types.Chunk) error
	GetFileMetadata(path string) (*types.FileMetadata, error)
	UpdateFileMetadata(meta *types.FileMetadata) error
	GetChunksByIDs(ids []string) ([]types.Chunk, error)
	GetChunksByIDsPreservingOrder(ids []string) ([]types.Chunk, error)
	GetChunksByFunctionNames(funcNames []string) ([]types.Chunk, error)
	GetContextChunksForFilePaths(paths []string) (map[string]*types.ContextChunk, error)
	GetChunkIDsForFile(filePath string) ([]string, error)
	GetAllTrackedFiles() ([]string, error)
	DeleteFileData(filePath string) error
	GetIndexingStats() (*IndexingStats, error)
	Close() error
}
