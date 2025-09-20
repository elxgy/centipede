package storage

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/pkg/types"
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

func (s *SQLiteStore) StoreChunks(chunks []*types.CodeChunk) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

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

	for _, chunk := range chunks {
		if _, err := stmt.Exec(chunk); err != nil {
			return err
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

func (s *SQLiteStore) GetChunksByIDs(ids []string) ([]*types.CodeChunk, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query, args, err := sqlx.In("SELECT * FROM code_chunks WHERE id IN (?)", ids)
	if err != nil {
		return nil, fmt.Errorf("failed to construct query: %w", err)
	}

	query = s.db.Rebind(query)

	var chunks []*types.CodeChunk
	err = s.db.Select(&chunks, query, args...)
	if err != nil {
		return nil, err
	}

	return chunks, nil
}

func (s *SQLiteStore) GetChunksByFunctionNames(funcNames []string) ([]*types.CodeChunk, error) {
	if len(funcNames) == 0 {
		return nil, nil
	}

	// Build a more flexible query that searches for both exact matches and partial matches
	var conditions []string
	var args []interface{}

	for _, funcName := range funcNames {
		// Add exact match condition
		conditions = append(conditions, "func_name = ?")
		args = append(args, funcName)

		// For qualified names like "store.GetChunksByIDs", also search for just "GetChunksByIDs"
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

	return chunks, nil
}

func (s *SQLiteStore) GetChunkIDsForFile(filePath string) ([]string, error) {
	var chunkIDs []string
	err := s.db.Select(&chunkIDs, "SELECT id FROM code_chunks WHERE file_path = ?", filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunk IDs for file %s: %w", filePath, err)
	}
	return chunkIDs, nil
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
		return fmt.Errorf("failed to delete chunks for file %s: %w", filePath, err)
	}

	_, err = tx.Exec("DELETE FROM file_metadata WHERE path = ?", filePath)
	if err != nil {
		return fmt.Errorf("failed to delete metadata for file %s: %w", filePath, err)
	}

	return tx.Commit()
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
