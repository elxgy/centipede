package storage

import "github.com/Cabritto-Corps/centipede/pkg/types"

type Storage interface {
	StoreChunks(chunks []types.Chunk) error
	GetFileMetadata(path string) (*types.FileMetadata, error)
	UpdateFileMetadata(meta *types.FileMetadata) error
	GetChunksByIDs(ids []string) ([]types.Chunk, error)
	GetChunksByFunctionNames(funcNames []string) ([]types.Chunk, error)
	GetContextChunksForFilePaths(paths []string) (map[string]*types.ContextChunk, error)
	GetChunkIDsForFile(filePath string) ([]string, error)
	GetAllTrackedFiles() ([]string, error)
	DeleteFileData(filePath string) error
	Close() error
}
