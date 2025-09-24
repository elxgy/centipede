package crawler

import (
	"os"
	"time"

	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/google/uuid"
)

type GeneralParser struct{}

func (p *GeneralParser) Parse(filePath string) ([]types.Chunk, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	chunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Content:      string(content),
		LastModified: time.Now(),
		IndexedAt:    time.Now(),
	}

	return []types.Chunk{chunk}, nil
}
