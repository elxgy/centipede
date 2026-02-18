package indexer

import (
	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/mapping"
	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/pkg/types"
)

type BleveIndexer struct {
	index  bleve.Index
	config *config.Config
}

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
	chunkMapping.AddFieldMappingsAt("Content", contentFieldMapping)

	funcNameFieldMapping := bleve.NewTextFieldMapping()
	funcNameFieldMapping.Analyzer = cfg.Indexing.Mapping.FuncNameFieldAnalyzer
	chunkMapping.AddFieldMappingsAt("FuncName", funcNameFieldMapping)

	langFieldMapping := bleve.NewTextFieldMapping()
	langFieldMapping.Analyzer = cfg.Indexing.Mapping.LangFieldAnalyzer
	chunkMapping.AddFieldMappingsAt("Language", langFieldMapping)

	docStringFieldMapping := bleve.NewTextFieldMapping()
	docStringFieldMapping.Analyzer = cfg.Indexing.Mapping.ContentFieldAnalyzer
	chunkMapping.AddFieldMappingsAt("DocString", docStringFieldMapping)

	signatureFieldMapping := bleve.NewTextFieldMapping()
	signatureFieldMapping.Analyzer = cfg.Indexing.Mapping.ContentFieldAnalyzer
	chunkMapping.AddFieldMappingsAt("Signature", signatureFieldMapping)

	packageFieldMapping := bleve.NewTextFieldMapping()
	packageFieldMapping.Analyzer = cfg.Indexing.Mapping.ContentFieldAnalyzer
	chunkMapping.AddFieldMappingsAt("Package", packageFieldMapping)

	typeFieldMapping := bleve.NewTextFieldMapping()
	typeFieldMapping.Analyzer = "keyword"
	chunkMapping.AddFieldMappingsAt("Type", typeFieldMapping)

	chunkMapping.AddSubDocumentMapping(cfg.Indexing.Mapping.EmbeddingFieldName, bleve.NewDocumentDisabledMapping())

	mapping.DefaultMapping = chunkMapping

	return mapping
}

func (b *BleveIndexer) IndexChunks(chunks []types.Chunk) error {
	batch := b.index.NewBatch()
	for _, chunk := range chunks {
		var id string
		var dataToIndex any

		switch v := chunk.(type) {
		case *types.CodeChunk:
			id = v.ID
			dataToIndex = struct {
				*types.CodeChunk
				Type string
			}{
				CodeChunk: v,
				Type:      "function",
			}
		case *types.ContextChunk:
			id = v.ID
			dataToIndex = struct {
				*types.ContextChunk
				Type string
			}{
				ContextChunk: v,
				Type:         "context",
			}
		}

		if id != "" {
			if err := batch.Index(id, dataToIndex); err != nil {
				return err
			}
		}
	}

	return b.index.Batch(batch)
}

func (b *BleveIndexer) SearchWithLimit(query string, limit int, minScore float64) ([]string, error) {
	searchRequest := bleve.NewSearchRequest(bleve.NewQueryStringQuery(query))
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
