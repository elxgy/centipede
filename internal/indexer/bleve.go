package indexer

import (
	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/mapping"
)

type BleveIndexer struct {
	index  bleve.Index
	config *config.Config
}

// CreateBleveIndexer creates or opens a Bleve index, creating a new one if needed.
func CreateBleveIndexer(cfg *config.Config) (*BleveIndexer, error) {
	indexPath := cfg.Storage.IndexPath
	index, err := bleve.Open(indexPath)
	if err != nil {
		mapping := buildMapping(cfg)
		index, err = bleve.New(indexPath, mapping)
		if err != nil {
			return nil, err
		}
	}
	return &BleveIndexer{index: index, config: cfg}, nil
}

func buildMapping(cfg *config.Config) mapping.IndexMapping {
	mapping := bleve.NewIndexMapping()
	mapping.DefaultAnalyzer = cfg.Indexing.Mapping.DefaultAnalyzer

	chunkMapping := bleve.NewDocumentMapping()

	contentFieldMapping := bleve.NewTextFieldMapping()
	contentFieldMapping.Analyzer = cfg.Indexing.Mapping.ContentFieldAnalyzer
	chunkMapping.AddFieldMappingsAt(cfg.Indexing.Mapping.ContentFieldName, contentFieldMapping)

	funcNameFieldMapping := bleve.NewTextFieldMapping()
	funcNameFieldMapping.Analyzer = cfg.Indexing.Mapping.FuncNameFieldAnalyzer
	chunkMapping.AddFieldMappingsAt(cfg.Indexing.Mapping.FuncNameFieldName, funcNameFieldMapping)

	langFieldMapping := bleve.NewTextFieldMapping()
	langFieldMapping.Analyzer = cfg.Indexing.Mapping.LangFieldAnalyzer
	chunkMapping.AddFieldMappingsAt(cfg.Indexing.Mapping.LangFieldName, langFieldMapping)

	chunkMapping.AddSubDocumentMapping(cfg.Indexing.Mapping.EmbeddingFieldName, bleve.NewDocumentDisabledMapping())

	mapping.AddDocumentMapping(cfg.Indexing.Mapping.CodeChunkDocName, chunkMapping)

	return mapping
}

func (b *BleveIndexer) IndexChunks(chunks []*types.CodeChunk) error {
	batch := b.index.NewBatch()
	for _, chunk := range chunks {
		err := batch.Index(chunk.ID, chunk)
		if err != nil {
			return err
		}
	}

	return b.index.Batch(batch)
}

func (b *BleveIndexer) SearchWithLimit(query string, limit int, minScore float64) ([]string, error) {
	queryStringQuery := bleve.NewQueryStringQuery(query)

	searchRequest := bleve.NewSearchRequest(queryStringQuery)
	searchRequest.Size = limit
	searchRequest.IncludeLocations = b.config.Search.IncludeLocations

	searchResult, err := b.index.Search(searchRequest)
	if err != nil {
		return nil, err
	}

	var ids []string

	for _, hit := range searchResult.Hits {
		if hit.Score >= minScore {
			ids = append(ids, hit.ID)
		}
	}

	return ids, nil
}

func (b *BleveIndexer) DeleteChunks(chunkIDs []string) error {
	batch := b.index.NewBatch()
	for _, chunkID := range chunkIDs {
		batch.Delete(chunkID)
	}

	return b.index.Batch(batch)
}

func (b *BleveIndexer) Close() error {
	return b.index.Close()
}
