package crawler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"
	"time"

	"github.com/elxgy/centipede/pkg/types"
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
	contentStr := string(content)
	lines := strings.Split(contentStr, "\n")

	var chunks []types.Chunk
	var contextFields strings.Builder

	var imports []string
	for _, i := range file.Imports {
		imports = append(imports, i.Path.Value)
	}

	var fileComments string
	if file.Doc != nil {
		fileComments = file.Doc.Text()
		contextFields.WriteString(fileComments)
		contextFields.WriteString("\n\n")
	}

	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			startLine := fset.Position(fn.Pos()).Line
			endLine := fset.Position(fn.End()).Line

			if startLine == 0 || endLine == 0 || startLine > endLine {
				continue
			}

			chunkContent := strings.Join(lines[startLine-1:endLine], "\n")

			var doc string
			if fn.Doc != nil {
				doc = fn.Doc.Text()
			}

			functionsCalled := extractFunctionCalls(fn)
			signature := extractSignature(fn, fset)
			displayFuncName := getDisplayFuncName(fn)

			id := fmt.Sprintf("%s:%s@%d", filePath, displayFuncName, startLine)
			codeChunk := &types.CodeChunk{
				ID:              id,
				FilePath:        filePath,
				FuncName:        displayFuncName,
				StartLine:       startLine,
				EndLine:         endLine,
				Content:         chunkContent,
				FunctionsCalled: functionsCalled,
				Language:        "go",
				Package:         file.Name.Name,
				Signature:       signature,
				DocString:       doc,
				IndexedAt:       time.Now(),
			}
			chunks = append(chunks, codeChunk)
		} else {
			start := fset.Position(decl.Pos()).Offset
			end := fset.Position(decl.End()).Offset
			if start >= 0 && end > start && end <= len(contentStr) {
				contextFields.WriteString(contentStr[start:end])
				contextFields.WriteString("\n\n")
			}
		}
	}

	contextChunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     "go",
		Content:      contextFields.String(),
		Imports:      imports,
		FileComments: fileComments,
		IndexedAt:    time.Now(),
	}
	chunks = append(chunks, contextChunk)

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

func getDisplayFuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	recv := fn.Recv.List[0]
	typeName := getTypeName(recv.Type)
	if typeName == "" {
		return fn.Name.Name
	}
	return typeName + "." + fn.Name.Name
}

func getTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return getTypeName(t.X)
	case *ast.SelectorExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return ident.Name + "." + t.Sel.Name
		}
	}
	return ""
}

func extractSignature(fn *ast.FuncDecl, fset *token.FileSet) string {
	decl := &ast.FuncDecl{
		Recv: fn.Recv,
		Name: fn.Name,
		Type: fn.Type,
		Body: nil,
	}
	var buf bytes.Buffer
	printer.Fprint(&buf, fset, decl)
	return strings.TrimSpace(buf.String())
}
