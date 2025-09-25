package crawler

import (
	"os"
	"path/filepath"

	"github.com/Cabritto-Corps/centipede/internal/config"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/sirupsen/logrus"
)

type Crawler struct {
	config         *config.Config
	supportedLangs map[string]bool
}

func CreateCrawler(cfg *config.Config) *Crawler {
	supportedLangs := make(map[string]bool)
	for _, lang := range cfg.Indexing.Languages {
		supportedLangs[lang] = true
	}
	return &Crawler{
		config:         cfg,
		supportedLangs: supportedLangs,
	}
}

// Crawl walks the directory and returns a channel of file paths to process.
func (c *Crawler) Crawl(root string) (<-chan string, error) {
	out := make(chan string)

	go func() {
		defer close(out)

		fsys := os.DirFS(root)
		err := doublestar.GlobWalk(fsys, "**", func(path string, d os.DirEntry) error {
			if c.shouldExclude(path, d) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}

			if !d.IsDir() && c.isSupported(path) {
				fullPath := filepath.Join(root, path)
				out <- fullPath
			}

			return nil
		})

		if err != nil {
			logrus.Errorf("Error walking directory: %v", err)
		}
	}()

	return out, nil
}

func (c *Crawler) shouldExclude(path string, d os.DirEntry) bool {
	for _, pattern := range c.config.Project.ExcludePatterns {
		matched, err := doublestar.PathMatch(pattern, path)
		if err != nil {
			logrus.Warnf("Invalid exclude pattern '%s': %v", pattern, err)
			continue
		}
		if matched {
			return true
		}
	}
	return false
}

func SupportedLanguages() []string {
	return []string{"go", "python"}
}

func LanguageExtensions() map[string]string {
	return map[string]string{
		".go": "go",
		".py": "python",
	}
}

func GetLanguageFromExtension(ext string) (string, bool) {
	lang, ok := LanguageExtensions()[ext]
	return lang, ok
}

func (c *Crawler) isSupported(path string) bool {
	ext := filepath.Ext(path)
	lang, ok := GetLanguageFromExtension(ext)
	if !ok {
		return false
	}

	return c.supportedLangs[lang]
}
