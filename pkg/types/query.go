package types

import "time"

// QueryRequest represents a user's query to the AI system
type QueryRequest struct {
	Text      string            `json:"text"`
	Context   string            `json:"context,omitempty"`
	Language  string            `json:"language,omitempty"`
	FilePath  string            `json:"file_path,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// QueryResponse represents the AI's response to a query
type QueryResponse struct {
	Text           string        `json:"text"`
	RelevantChunks []CodeChunk   `json:"relevant_chunks"`
	Sources        []string      `json:"sources"`
	Confidence     float64       `json:"confidence"`
	ProcessingTime time.Duration `json:"processing_time"`
	TokensUsed     int           `json:"tokens_used"`
	Timestamp      time.Time     `json:"timestamp"`
}

// SearchResult represents the result of a code search operation
type SearchResult struct {
	Chunks    []CodeChunk            `json:"chunks"`
	TotalHits int                    `json:"total_hits"`
	QueryTime time.Duration          `json:"query_time"`
	MaxScore  float64                `json:"max_score"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
}

// IndexingResult represents the result of an indexing operation
type IndexingResult struct {
	FilesProcessed int           `json:"files_processed"`
	ChunksCreated  int           `json:"chunks_created"`
	ChunksUpdated  int           `json:"chunks_updated"`
	Errors         []IndexError  `json:"errors,omitempty"`
	Duration       time.Duration `json:"duration"`
	StartTime      time.Time     `json:"start_time"`
	EndTime        time.Time     `json:"end_time"`
}

// IndexError represents an error that occurred during indexing
type IndexError struct {
	FilePath string `json:"file_path"`
	Error    string `json:"error"`
	Line     int    `json:"line,omitempty"`
}
