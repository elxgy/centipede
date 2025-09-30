package app

import (
	"io"

	"github.com/elxgy/centipede/internal/config"
	"github.com/elxgy/centipede/internal/errors"
	"github.com/elxgy/centipede/internal/indexer"
	"github.com/elxgy/centipede/internal/storage"
	"github.com/sirupsen/logrus"
)

type Factory struct{}

func NewFactory() *Factory {
	return &Factory{}
}

func (f *Factory) CreateApplication() (*Application, error) {
	return f.createApplicationWithLogging(false)
}

func (f *Factory) CreateApplicationForTUI() (*Application, error) {
	return f.createApplicationWithLogging(true)
}

func (f *Factory) createApplicationWithLogging(tuiMode bool) (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, errors.WrapConfigError(err)
	}

	f.configureLogging(cfg, tuiMode)

	store, err := storage.CreateSQLiteStore(cfg)
	if err != nil {
		return nil, errors.WrapStorageError(err)
	}

	idx, err := indexer.CreateBleveIndexer(cfg)
	if err != nil {
		store.Close()
		return nil, errors.WrapIndexerError(err)
	}

	return NewApplication(cfg, store, idx), nil
}

func (f *Factory) configureLogging(cfg *config.Config, tuiMode bool) {
	if tuiMode {
		logrus.SetOutput(io.Discard)
		logrus.SetLevel(logrus.PanicLevel)
	} else {
		if level, err := logrus.ParseLevel(cfg.Logging.Level); err == nil {
			logrus.SetLevel(level)
		}
		logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	}
}
