package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// Chunk is an interface representing a piece of indexable content.
type Chunk interface {
	GetType() string
	GetFilePath() string
	GetContent() string
}

// JSONStringSlice implements SQL Scanner/Valuer for automatic JSON conversion.
type JSONStringSlice []string

func (s *JSONStringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Scan source was not []byte; it was %T", value)
	}
	if len(b) == 0 {
		*s = nil
		return nil
	}
	return json.Unmarshal(b, s)
}

func (s JSONStringSlice) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// CodeChunk represents a single function or method.
type CodeChunk struct {
	ID              string          `json:"id" db:"id"`
	FilePath        string          `json:"file_path" db:"file_path"`
	FuncName        string          `json:"func_name" db:"func_name"`
	StartLine       int             `json:"start_line" db:"start_line"`
	EndLine         int             `json:"end_line" db:"end_line"`
	Content         string          `json:"content" db:"content"`
	FunctionsCalled JSONStringSlice `json:"functions_called" db:"functions_called"`

	Language     string          `json:"language" db:"language"`
	Package      string          `json:"package" db:"package"`
	Signature    string          `json:"signature" db:"signature"`
	DocString    string          `json:"doc_string" db:"doc_string"`
	Complexity   int             `json:"complexity" db:"complexity"`
	Dependencies JSONStringSlice `json:"dependencies" db:"dependencies"`
	Tags         JSONStringSlice `json:"tags" db:"tags"`

	Hash         string    `json:"hash" db:"hash"`
	LastModified time.Time `json:"last_modified" db:"last_modified"`
	IndexedAt    time.Time `json:"indexed_at" db:"indexed_at"`

	Embedding   []float32 `json:"embedding,omitempty" db:"-"`
	SearchScore float64   `json:"search_score,omitempty" db:"-"`
}

func (c *CodeChunk) GetType() string {
	return "function"
}

func (c *CodeChunk) GetFilePath() string {
	return c.FilePath
}

func (c *CodeChunk) GetContent() string {
	return c.Content
}

// ContextChunk represents the file-level context (imports, comments, globals).
type ContextChunk struct {
	ID           string          `json:"id" db:"id"`
	FilePath     string          `json:"file_path" db:"file_path"`
	Language     string          `json:"language" db:"language"`
	Content      string          `json:"content" db:"content"`
	Imports      JSONStringSlice `json:"imports" db:"imports"`
	FileComments string          `json:"file_comments" db:"file_comments"`

	Hash         string    `json:"hash" db:"hash"`
	LastModified time.Time `json:"last_modified" db:"last_modified"`
	IndexedAt    time.Time `json:"indexed_at" db:"indexed_at"`

	Embedding   []float32 `json:"embedding,omitempty" db:"-"`
	SearchScore float64   `json:"search_score,omitempty" db:"-"`
}

func (c *ContextChunk) GetType() string {
	return "context"
}

func (c *ContextChunk) GetFilePath() string {
	return c.FilePath
}

func (c *ContextChunk) GetContent() string {
	return c.Content
}

type FileMetadata struct {
	Path         string    `json:"path" db:"path"`
	Hash         string    `json:"hash" db:"hash"`
	LastModified time.Time `json:"last_modified" db:"last_modified"`
	Language     string    `json:"language" db:"language"`
	Size         int64     `json:"size" db:"size"`
}

type ProjectState struct {
	RootPath    string    `json:"root_path" db:"root_path"`
	LastIndexed time.Time `json:"last_indexed" db:"last_indexed"`
	TotalFiles  int       `json:"total_files" db:"total_files"`
	TotalChunks int       `json:"total_chunks" db:"total_chunks"`
	Version     string    `json:"version" db:"version"`
}