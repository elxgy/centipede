package crawler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"

	"github.com/Cabritto-Corps/centipede/pkg/types"
)

type GoParser struct{}

func (p *GoParser) Parse(filePath string) ([]*types.CodeChunk, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")

	var chunks []*types.CodeChunk
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		startLine := fset.Position(fn.Pos()).Line
		endLine := fset.Position(fn.End()).Line

		if startLine == 0 || endLine == 0 || startLine > endLine {
			return true
		}

		chunkContent := strings.Join(lines[startLine-1:endLine], "\n")

		var doc string
		if fn.Doc != nil {
			doc = fn.Doc.Text()
		}

		id := fmt.Sprintf("%s:%s@%d", filePath, fn.Name.Name, startLine)
		chunks = append(chunks, &types.CodeChunk{
			ID:        id,
			FilePath:  filePath,
			FuncName:  fn.Name.Name,
			StartLine: startLine,
			EndLine:   endLine,
			Content:   chunkContent,
			Language:  "go",
			Package:   file.Name.Name,
			DocString: doc,
		})

		return true
	})

	return chunks, nil
}
