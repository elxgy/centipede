package crawler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"time"

	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/google/uuid"
)

type GoParser struct{}

func (p *GoParser) Parse(filePath string) ([]types.Chunk, error) {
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
	var chunks []types.Chunk
	var funcChunks []*types.CodeChunk
	
	var imports []string
	for _, i := range file.Imports {
		imports = append(imports, i.Path.Value)
	}

	var fileComments string
	if file.Doc != nil {
		fileComments = file.Doc.Text()
	}

	// Placeholder for content outside functions
	// A more sophisticated approach would be to subtract function bodies from the total file content.
	contextContent := string(content) // Simple approach for now

	contextChunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     "go",
		Content:      contextContent,
		Imports:      imports,
		FileComments: fileComments,
		IndexedAt:    time.Now(),
	}
	chunks = append(chunks, contextChunk)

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

		functionsCalled := extractFunctionCalls(fn)

		id := fmt.Sprintf("%s:%s@%d", filePath, fn.Name.Name, startLine)
		codeChunk := &types.CodeChunk{
			ID:              id,
			FilePath:        filePath,
			FuncName:        fn.Name.Name,
			StartLine:       startLine,
			EndLine:         endLine,
			Content:         chunkContent,
			FunctionsCalled: functionsCalled,
			Language:        "go",
			Package:         file.Name.Name,
			DocString:       doc,
			IndexedAt:       time.Now(),
		}
		funcChunks = append(funcChunks, codeChunk)
		chunks = append(chunks, codeChunk)

		return true
	})

	return chunks, nil
}

func extractFunctionCalls(fn *ast.FuncDecl) []string {
	var calls []string
	seen := make(map[string]bool)

	if fn.Body == nil {
		return calls
	}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			var funcName string

			switch fun := node.Fun.(type) {
			case *ast.Ident:
				funcName = fun.Name
			case *ast.SelectorExpr:
				if ident, ok := fun.X.(*ast.Ident); ok {
					qualifiedName := ident.Name + "." + fun.Sel.Name
					simpleName := fun.Sel.Name

					if !seen[qualifiedName] {
						calls = append(calls, qualifiedName)
						seen[qualifiedName] = true
					}

					if !seen[simpleName] {
						calls = append(calls, simpleName)
						seen[simpleName] = true
					}
				} else {
					funcName = fun.Sel.Name
				}
			}

			if funcName != "" && !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		}
		return true
	})

	return calls
}