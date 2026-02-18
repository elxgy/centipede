package crawler

import (
	"os"
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/elxgy/centipede/internal/config"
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
	return []string{"go", "python", "general"}
}

func LanguageExtensions() map[string]string {
	return map[string]string{
		".go":  "go",
		".py":  "python",
		".js":  "javascript",
		".jsx": "javascript",
		".ts":  "typescript",
		".tsx": "typescript",
		".rs":  "rust",
		".java": "java",
		".c":   "c",
		".cpp": "cpp",
		".h":   "c",
		".hpp": "cpp",
		".rb":  "ruby",
		".php": "php",
		".sh":  "bash",
		".md":  "markdown",
		".sql": "sql",
	}
}

var generalExtensions = map[string]bool{
	".js": true, ".jsx": true, ".ts": true, ".tsx": true, ".rs": true,
	".java": true, ".c": true, ".cpp": true, ".h": true, ".hpp": true,
	".rb": true, ".php": true, ".sh": true, ".bash": true, ".zsh": true,
	".md": true, ".sql": true, ".json": true, ".yaml": true, ".yml": true,
	".toml": true, ".xml": true, ".html": true, ".css": true, ".scss": true,
	".vue": true, ".svelte": true, ".kt": true, ".kts": true, ".scala": true,
	".swift": true, ".m": true, ".mm": true, ".lua": true, ".r": true,
}

func GetLanguageFromExtension(ext string) (string, bool) {
	lang, ok := LanguageExtensions()[ext]
	return lang, ok
}

func IsGeneralExtension(ext string) bool {
	return generalExtensions[ext]
}

func (c *Crawler) isSupported(path string) bool {
	ext := filepath.Ext(path)
	if lang, ok := GetLanguageFromExtension(ext); ok && c.supportedLangs[lang] {
		return true
	}
	return c.supportedLangs["general"] && IsGeneralExtension(ext)
}
