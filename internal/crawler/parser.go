package crawler

import (
	"path/filepath"

	"github.com/Cabritto-Corps/centipede/pkg/types"
)

type Parser interface {
	Parse(filePath string) ([]types.Chunk, error)
}

func GetParser(filePath string) Parser {
	extension := filepath.Ext(filePath)
	switch extension {
	case ".go":
		return &GoParser{}
	case ".py":
		return &PythonParser{}
	default:
		return &GeneralParser{}
	}
}