package types

type HealthResponse struct {
	Status      string `json:"status"`
	Version     string `json:"version"`
	IndexHealth string `json:"index_health"`
	DBHealth    string `json:"db_health"`
}

type StatusResponse struct {
	ProjectState  ProjectState `json:"project_state"`
	IndexStats    IndexStats   `json:"index_stats"`
	LastOperation string       `json:"last_operation"`
	IsIndexing    bool         `json:"is_indexing"`
}

type IndexStats struct {
	TotalDocuments int      `json:"total_documents"`
	IndexSize      int64    `json:"index_size_bytes"`
	Languages      []string `json:"languages"`
	LastUpdated    string   `json:"last_updated"`
}

type ConfigResponse struct {
	ProjectRoot     string   `json:"project_root"`
	Languages       []string `json:"languages"`
	ExcludePatterns []string `json:"exclude_patterns"`
	IndexPath       string   `json:"index_path"`
	DBPath          string   `json:"db_path"`
}

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}
