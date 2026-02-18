package crawler

import (
	"os"
	"path/filepath"
	"time"

	"github.com/elxgy/centipede/pkg/types"
	"github.com/google/uuid"
)

type GeneralParser struct{}

func (p *GeneralParser) Parse(filePath string) ([]types.Chunk, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	ext := filepath.Ext(filePath)
	language := ""
	if lang, ok := GetLanguageFromExtension(ext); ok {
		language = lang
	}

	chunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     language,
		Content:      string(content),
		LastModified: time.Now(),
		IndexedAt:    time.Now(),
	}

	return []types.Chunk{chunk}, nil
}
