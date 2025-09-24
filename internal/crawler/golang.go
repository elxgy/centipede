package crawler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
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

	var chunks []types.Chunk
	var funcNodes []*ast.FuncDecl

	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			funcNodes = append(funcNodes, fn)
		}
		return true
	})

	// Extract CodeChunks
	for _, fn := range funcNodes {
		startPos := fset.Position(fn.Pos()).Offset
		endPos := fset.Position(fn.End()).Offset

		if startPos < 0 || endPos < 0 || startPos >= endPos || endPos > len(content) {
			continue
		}

		chunkContent := content[startPos:endPos]

		var doc string
		if fn.Doc != nil {
			doc = fn.Doc.Text()
		}

		functionsCalled := extractFunctionCalls(fn)

		id := fmt.Sprintf("%s:%s@%d", filePath, fn.Name.Name, fset.Position(fn.Pos()).Line)
		codeChunk := &types.CodeChunk{
			ID:              id,
			FilePath:        filePath,
			FuncName:        fn.Name.Name,
			StartLine:       fset.Position(fn.Pos()).Line,
			EndLine:         fset.Position(fn.End()).Line,
			Content:         string(chunkContent),
			FunctionsCalled: functionsCalled,
			Language:        "go",
			Package:         file.Name.Name,
			DocString:       doc,
			IndexedAt:       time.Now(),
		}
		chunks = append(chunks, codeChunk)
	}

	// Extract ContextChunk
	var imports []string
	for _, i := range file.Imports {
		imports = append(imports, i.Path.Value)
	}

	var fileComments string
	if file.Doc != nil {
		fileComments = file.Doc.Text()
	}

	contextContent := getContextContent(content, fset, funcNodes)

	contextChunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     "go",
		Content:      string(contextContent),
		Imports:      imports,
		FileComments: fileComments,
		IndexedAt:    time.Now(),
	}
	chunks = append(chunks, contextChunk)

	return chunks, nil
}

func getContextContent(fileContent []byte, fset *token.FileSet, funcs []*ast.FuncDecl) []byte {
	if len(funcs) == 0 {
		return fileContent
	}

	type span struct{ start, end int }
	var funcSpans []span
	for _, fn := range funcs {
		funcSpans = append(funcSpans, span{
			start: fset.Position(fn.Pos()).Offset,
			end:   fset.Position(fn.End()).Offset,
		})
	}

	sort.Slice(funcSpans, func(i, j int) bool {
		return funcSpans[i].start < funcSpans[j].start
	})

	var contextBytes bytes.Buffer
	lastEnd := 0
	for _, s := range funcSpans {
		if s.start > lastEnd {
			contextBytes.Write(fileContent[lastEnd:s.start])
		}
		lastEnd = s.end
	}

	if lastEnd < len(fileContent) {
		contextBytes.Write(fileContent[lastEnd:])
	}

	return contextBytes.Bytes()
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
