package storage

import "github.com/Cabritto-Corps/centipede/pkg/types"

type Storage interface {
	StoreChunks(chunks []*types.CodeChunk) error
	GetFileMetadata(path string) (*types.FileMetadata, error)
	UpdateFileMetadata(meta *types.FileMetadata) error
	GetChunksByIDs(ids []string) ([]*types.CodeChunk, error)
	GetChunksByFunctionNames(funcNames []string) ([]*types.CodeChunk, error)
	GetChunkIDsForFile(filePath string) ([]string, error)
	GetAllTrackedFiles() ([]string, error)
	DeleteFileData(filePath string) error
	Close() error
}
