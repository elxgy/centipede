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
		mapping := buildMapping()
		index, err = bleve.New(indexPath, mapping)
		if err != nil {
			return nil, err
		}
	}
	return &BleveIndexer{index: index, config: cfg}, nil
}

func buildMapping() mapping.IndexMapping {
	mapping := bleve.NewIndexMapping()
	mapping.DefaultAnalyzer = "en"

	chunkMapping := bleve.NewDocumentMapping()

	contentFieldMapping := bleve.NewTextFieldMapping()
	contentFieldMapping.Analyzer = "en"
	chunkMapping.AddFieldMappingsAt("content", contentFieldMapping)

	funcNameFieldMapping := bleve.NewTextFieldMapping()
	funcNameFieldMapping.Analyzer = "keyword"
	chunkMapping.AddFieldMappingsAt("funcname", funcNameFieldMapping)

	langFieldMapping := bleve.NewTextFieldMapping()
	langFieldMapping.Analyzer = "keyword"
	chunkMapping.AddFieldMappingsAt("language", langFieldMapping)

	chunkMapping.AddSubDocumentMapping("embedding", bleve.NewDocumentDisabledMapping())

	mapping.AddDocumentMapping("CodeChunk", chunkMapping)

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
	searchRequest.IncludeLocations = false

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
