package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/crawler"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/elxgy/centipede/pkg/types"
	"github.com/sirupsen/logrus"
)

type IndexerEngine struct {
	Cfg   *config.Config
	Store storage.Storage
	Idx   indexer.Indexer
}

func CreateIndexerEngine(cfg *config.Config, store storage.Storage, idx indexer.Indexer) *IndexerEngine {
	return &IndexerEngine{
		Cfg:   cfg,
		Store: store,
		Idx:   idx,
	}
}

func (e *IndexerEngine) Run(rootPath string) error {
	cr := crawler.CreateCrawler(e.Cfg)
	filesChan, err := cr.Crawl(rootPath)
	if err != nil {
		return fmt.Errorf("failed to start crawling: %w", err)
	}

	var processedFiles, skippedFiles, totalFiles, deletedFiles int
	currentFiles := make(map[string]bool)

	for filePath := range filesChan {
		totalFiles++
		currentFiles[filePath] = true

		file, err := os.Open(filePath)
		if err != nil {
			logrus.Warnf("Failed to open file %s: %v", filePath, err)
			continue
		}

		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			file.Close()
			logrus.Warnf("Failed to hash file %s: %v", filePath, err)
			continue
		}
		currentHash := hex.EncodeToString(hasher.Sum(nil))

		info, err := file.Stat()
		if err != nil {
			file.Close()
			logrus.Warnf("Failed to get file info for %s: %v", filePath, err)
			continue
		}
		currentModTime := info.ModTime()
		file.Close()

		if e.Cfg.Indexing.MaxFileSize > 0 && info.Size() > e.Cfg.Indexing.MaxFileSize {
			logrus.Debugf("Skipping oversized file: %s (%d bytes)", filePath, info.Size())
			skippedFiles++
			continue
		}

		oldMeta, err := e.Store.GetFileMetadata(filePath)
		if err != nil {
			logrus.Warnf("Failed to get metadata for %s: %v", filePath, err)
			continue
		}

		if oldMeta != nil && oldMeta.LastModified.Equal(currentModTime) && oldMeta.Hash == currentHash {
			logrus.Debugf("Skipping unchanged file: %s", filePath)
			skippedFiles++
			continue
		}

		if oldMeta != nil {
			logrus.Debugf("Removing old chunks for modified file: %s", filePath)
			if err := e.removeFileFromIndex(filePath); err != nil {
				logrus.Warnf("Failed to remove old chunks for %s: %v", filePath, err)
			}
		}

		logrus.Infof("Processing modified file: %s", filePath)
		parser := crawler.GetParser(filePath)
		if parser == nil {
			skippedFiles++
			continue
		}

		chunks, err := parser.Parse(filePath)
		if err != nil {
			logrus.Warnf("Failed to parse file %s: %v", filePath, err)
			continue
		}

		if len(chunks) > 0 {
			if err := e.Store.StoreChunks(chunks); err != nil {
				logrus.Errorf("Failed to store chunks for %s: %v", filePath, err)
				continue
			}
			if err := e.Idx.IndexChunks(chunks); err != nil {
				logrus.Errorf("Failed to index chunks for %s: %v", filePath, err)
				continue
			}
		}

		language := ""
		if lang, ok := crawler.GetLanguageFromExtension(filepath.Ext(filePath)); ok {
			language = lang
		}

		newMeta := &types.FileMetadata{
			Path:         filePath,
			Hash:         currentHash,
			LastModified: currentModTime,
			Language:     language,
			Size:         info.Size(),
		}
		if err := e.Store.UpdateFileMetadata(newMeta); err != nil {
			logrus.Errorf("Failed to update metadata for %s: %v", filePath, err)
			continue
		}
		processedFiles++
	}

	deletedFiles, err = e.cleanupDeletedFiles(currentFiles)
	if err != nil {
		logrus.Errorf("Failed to cleanup deleted files: %v", err)
	}

	logrus.Infof("Indexing complete.")
	logrus.Infof("Summary: %d total files, %d processed, %d skipped (unchanged), %d deleted.",
		totalFiles, processedFiles, skippedFiles, deletedFiles)

	if processedFiles == 0 && deletedFiles == 0 && totalFiles > 0 {
		logrus.Info("Everything is up-to-date.")
	}

	return nil
}

func (e *IndexerEngine) removeFileFromIndex(filePath string) error {
	chunkIDs, err := e.Store.GetChunkIDsForFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to get chunk IDs for file %s: %w", filePath, err)
	}

	if len(chunkIDs) > 0 {
		if err := e.Idx.DeleteChunks(chunkIDs); err != nil {
			return fmt.Errorf("failed to delete chunks from index for file %s: %w", filePath, err)
		}
	}

	return nil
}

func (e *IndexerEngine) cleanupDeletedFiles(currentFiles map[string]bool) (int, error) {
	trackedFiles, err := e.Store.GetAllTrackedFiles()
	if err != nil {
		return 0, fmt.Errorf("failed to get tracked files: %w", err)
	}

	deletedCount := 0

	for _, trackedFile := range trackedFiles {
		if !currentFiles[trackedFile] {
			logrus.Infof("Cleaning up deleted file: %s", trackedFile)

			if err := e.removeFileFromIndex(trackedFile); err != nil {
				logrus.Errorf("Failed to remove deleted file %s from index: %v", trackedFile, err)
				continue
			}

			if err := e.Store.DeleteFileData(trackedFile); err != nil {
				logrus.Errorf("Failed to delete file data for %s: %v", trackedFile, err)
				continue
			}

			deletedCount++
		}
	}

	return deletedCount, nil
}
