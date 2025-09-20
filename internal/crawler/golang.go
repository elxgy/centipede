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

		// Extract function calls from the function body
		functionsCalled := extractFunctionCalls(fn)

		id := fmt.Sprintf("%s:%s@%d", filePath, fn.Name.Name, startLine)
		chunks = append(chunks, &types.CodeChunk{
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
		})

		return true
	})

	return chunks, nil
}

// extractFunctionCalls extracts function calls from a function declaration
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
				// Simple function call: functionName()
				funcName = fun.Name
			case *ast.SelectorExpr:
				// Method call: obj.method() or package.function()
				if ident, ok := fun.X.(*ast.Ident); ok {
					// Store both the qualified name and just the function name
					qualifiedName := ident.Name + "." + fun.Sel.Name
					simpleName := fun.Sel.Name

					// Add qualified name
					if !seen[qualifiedName] {
						calls = append(calls, qualifiedName)
						seen[qualifiedName] = true
					}

					// Also add simple name for better matching
					if !seen[simpleName] {
						calls = append(calls, simpleName)
						seen[simpleName] = true
					}
				} else {
					// For more complex expressions, just use the method name
					funcName = fun.Sel.Name
				}
			}

			// Add to list if not already seen and not empty
			if funcName != "" && !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		}
		return true
	})

	return calls
}
