package storage

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/pkg/types"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

type SQLiteStore struct {
	db *sqlx.DB
}

func CreateSQLiteStore(cfg *config.Config) (*SQLiteStore, error) {
	db, err := sqlx.Connect("sqlite3", cfg.Storage.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	store := &SQLiteStore{db: db}
	if err := store.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return store, nil
}

func (s *SQLiteStore) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS code_chunks (
		id TEXT PRIMARY KEY,
		file_path TEXT NOT NULL,
		func_name TEXT NOT NULL,
		start_line INTEGER NOT NULL,
		end_line INTEGER NOT NULL,
		content TEXT NOT NULL,
		functions_called TEXT,
		language TEXT,
		package TEXT,
		signature TEXT,
		doc_string TEXT,
		complexity INTEGER,
		dependencies TEXT,
		tags TEXT,
		hash TEXT,
		last_modified TIMESTAMP,
		indexed_at TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS context_chunks (
		id TEXT PRIMARY KEY,
		file_path TEXT NOT NULL,
		language TEXT,
		content TEXT,
		imports TEXT,
		file_comments TEXT,
		hash TEXT,
		last_modified TIMESTAMP,
		indexed_at TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS file_metadata (
		path TEXT PRIMARY KEY,
		hash TEXT NOT NULL,
		last_modified TIMESTAMP NOT NULL,
		language TEXT,
		size INTEGER
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLiteStore) StoreChunks(chunks []types.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}

	codeChunks := make([]*types.CodeChunk, 0, len(chunks))
	contextChunks := make([]*types.ContextChunk, 0, len(chunks)/10)

	for _, chunk := range chunks {
		switch c := chunk.(type) {
		case *types.CodeChunk:
			codeChunks = append(codeChunks, c)
		case *types.ContextChunk:
			contextChunks = append(contextChunks, c)
		}
	}

	return s.insertChunksInTransaction(codeChunks, contextChunks)
}

func (s *SQLiteStore) insertChunksInTransaction(codeChunks []*types.CodeChunk, contextChunks []*types.ContextChunk) error {

	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if len(codeChunks) > 0 {
		stmt, err := tx.PrepareNamed(`
			INSERT OR REPLACE INTO code_chunks (
				id, file_path, func_name, start_line, end_line, content, functions_called, 
				language, package, signature, doc_string, complexity, dependencies, tags, 
				hash, last_modified, indexed_at
			) VALUES (
				:id, :file_path, :func_name, :start_line, :end_line, :content, :functions_called, 
				:language, :package, :signature, :doc_string, :complexity, :dependencies, :tags, 
				:hash, :last_modified, :indexed_at
			)
		`)
		if err != nil {
			return err
		}

		for _, chunk := range codeChunks {
			if _, err := stmt.Exec(chunk); err != nil {
				return err
			}
		}
	}

	if len(contextChunks) > 0 {
		stmt, err := tx.PrepareNamed(`
			INSERT OR REPLACE INTO context_chunks (
				id, file_path, language, content, imports, file_comments, 
				hash, last_modified, indexed_at
			) VALUES (
				:id, :file_path, :language, :content, :imports, :file_comments, 
				:hash, :last_modified, :indexed_at
			)
		`)
		if err != nil {
			return err
		}

		for _, chunk := range contextChunks {
			if _, err := stmt.Exec(chunk); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *SQLiteStore) GetFileMetadata(path string) (*types.FileMetadata, error) {
	var meta types.FileMetadata
	err := s.db.Get(&meta, "SELECT * FROM file_metadata WHERE path = ?", path)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &meta, nil
}

func (s *SQLiteStore) UpdateFileMetadata(meta *types.FileMetadata) error {
	query := `
		INSERT OR REPLACE INTO file_metadata (path, hash, last_modified, language, size)
		VALUES (:path, :hash, :last_modified, :language, :size)
	`
	_, err := s.db.NamedExec(query, meta)
	return err
}

func (s *SQLiteStore) GetChunksByIDs(ids []string) ([]types.Chunk, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query, args, err := sqlx.In("SELECT * FROM code_chunks WHERE id IN (?)", ids)
	if err != nil {
		return nil, fmt.Errorf("failed to construct query: %w", err)
	}
	query = s.db.Rebind(query)

	var codeChunks []*types.CodeChunk
	err = s.db.Select(&codeChunks, query, args...)
	if err != nil {
		return nil, err
	}

	query, args, err = sqlx.In("SELECT * FROM context_chunks WHERE id IN (?)", ids)
	if err != nil {
		return nil, fmt.Errorf("failed to construct query: %w", err)
	}
	query = s.db.Rebind(query)

	var contextChunks []*types.ContextChunk
	err = s.db.Select(&contextChunks, query, args...)
	if err != nil {
		return nil, err
	}

	result := make([]types.Chunk, 0, len(codeChunks)+len(contextChunks))
	for _, c := range codeChunks {
		result = append(result, c)
	}
	for _, c := range contextChunks {
		result = append(result, c)
	}

	return result, nil
}

func (s *SQLiteStore) GetChunksByIDsPreservingOrder(ids []string) ([]types.Chunk, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	chunks, err := s.GetChunksByIDs(ids)
	if err != nil {
		return nil, err
	}

	chunkMap := make(map[string]types.Chunk)
	for _, chunk := range chunks {
		var id string
		switch c := chunk.(type) {
		case *types.CodeChunk:
			id = c.ID
		case *types.ContextChunk:
			id = c.ID
		default:
			continue
		}
		chunkMap[id] = chunk
	}

	result := make([]types.Chunk, 0, len(ids))
	for _, id := range ids {
		if chunk, ok := chunkMap[id]; ok {
			result = append(result, chunk)
		}
	}
	return result, nil
}

func (s *SQLiteStore) GetContextChunksForFilePaths(paths []string) (map[string]*types.ContextChunk, error) {
	if len(paths) == 0 {
		return nil, nil
	}

	query, args, err := sqlx.In("SELECT * FROM context_chunks WHERE file_path IN (?)", paths)
	if err != nil {
		return nil, fmt.Errorf("failed to construct query: %w", err)
	}
	query = s.db.Rebind(query)

	var contextChunks []*types.ContextChunk
	err = s.db.Select(&contextChunks, query, args...)
	if err != nil {
		return nil, err
	}

	resultMap := make(map[string]*types.ContextChunk)
	for _, chunk := range contextChunks {
		resultMap[chunk.FilePath] = chunk
	}

	return resultMap, nil
}

func (s *SQLiteStore) GetChunksByFunctionNames(funcNames []string) ([]types.Chunk, error) {
	if len(funcNames) == 0 {
		return nil, nil
	}

	var conditions []string
	var args []interface{}

	for _, funcName := range funcNames {
		conditions = append(conditions, "func_name = ?")
		args = append(args, funcName)

		if strings.Contains(funcName, ".") {
			parts := strings.Split(funcName, ".")
			if len(parts) == 2 {
				simpleName := parts[1]
				conditions = append(conditions, "func_name = ?")
				args = append(args, simpleName)
			}
		}
	}

	if len(conditions) == 0 {
		return nil, nil
	}

	query := fmt.Sprintf("SELECT * FROM code_chunks WHERE %s", strings.Join(conditions, " OR "))

	var chunks []*types.CodeChunk
	err := s.db.Select(&chunks, query, args...)
	if err != nil {
		return nil, err
	}

	result := make([]types.Chunk, len(chunks))
	for i, c := range chunks {
		result[i] = c
	}

	return result, nil
}

func (s *SQLiteStore) GetChunkIDsForFile(filePath string) ([]string, error) {
	var codeChunkIDs []string
	err := s.db.Select(&codeChunkIDs, "SELECT id FROM code_chunks WHERE file_path = ?", filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get code chunk IDs for file %s: %w", filePath, err)
	}

	var contextChunkIDs []string
	err = s.db.Select(&contextChunkIDs, "SELECT id FROM context_chunks WHERE file_path = ?", filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get context chunk IDs for file %s: %w", filePath, err)
	}

	return append(codeChunkIDs, contextChunkIDs...), nil
}

func (s *SQLiteStore) GetAllTrackedFiles() ([]string, error) {
	var filePaths []string
	err := s.db.Select(&filePaths, "SELECT path FROM file_metadata")
	if err != nil {
		return nil, fmt.Errorf("failed to get tracked files: %w", err)
	}
	return filePaths, nil
}

func (s *SQLiteStore) DeleteFileData(filePath string) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec("DELETE FROM code_chunks WHERE file_path = ?", filePath)
	if err != nil {
		return fmt.Errorf("failed to delete code chunks for file %s: %w", filePath, err)
	}

	_, err = tx.Exec("DELETE FROM context_chunks WHERE file_path = ?", filePath)
	if err != nil {
		return fmt.Errorf("failed to delete context chunks for file %s: %w", filePath, err)
	}

	_, err = tx.Exec("DELETE FROM file_metadata WHERE path = ?", filePath)
	if err != nil {
		return fmt.Errorf("failed to delete metadata for file %s: %w", filePath, err)
	}

	return tx.Commit()
}

func (s *SQLiteStore) GetIndexingStats() (*IndexingStats, error) {
	var fileCount int64
	err := s.db.Get(&fileCount, "SELECT COUNT(*) FROM file_metadata")
	if err != nil {
		return nil, fmt.Errorf("failed to get file count: %w", err)
	}

	var codeChunkCount int64
	err = s.db.Get(&codeChunkCount, "SELECT COUNT(*) FROM code_chunks")
	if err != nil {
		return nil, fmt.Errorf("failed to get code chunk count: %w", err)
	}

	var contextChunkCount int64
	err = s.db.Get(&contextChunkCount, "SELECT COUNT(*) FROM context_chunks")
	if err != nil {
		return nil, fmt.Errorf("failed to get context chunk count: %w", err)
	}

	return &IndexingStats{
		FileCount:         fileCount,
		CodeChunkCount:    codeChunkCount,
		ContextChunkCount: contextChunkCount,
	}, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
