package crawler

import (
	"context"
	"fmt"
	"os"

	"github.com/Cabritto-Corps/centipede/pkg/types"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

type PythonParser struct{}

func (p *PythonParser) Parse(filePath string) ([]*types.CodeChunk, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	parser := sitter.NewParser()
	parser.SetLanguage(python.GetLanguage())

	tree, err := parser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, err
	}

	q, err := sitter.NewQuery([]byte(`
		(function_definition
			name: (identifier) @name)
			@function
	`), python.GetLanguage())
	if err != nil {
		return nil, err
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(q, tree.RootNode())

	var chunks []*types.CodeChunk
	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}
		m = qc.FilterPredicates(m, content)

		var funcName string
		var funcNode *sitter.Node

		for _, c := range m.Captures {
			captureName := q.CaptureNameForId(c.Index)
			if captureName == "name" {
				funcName = c.Node.Content(content)
			} else if captureName == "function" {
				funcNode = c.Node
			}
		}

		if funcNode != nil && funcName != "" {
			startLine := int(funcNode.StartPoint().Row) + 1
			endLine := int(funcNode.EndPoint().Row) + 1
			funcContent := funcNode.Content(content)

			id := fmt.Sprintf("%s:%s@%d", filePath, funcName, startLine)
			chunks = append(chunks, &types.CodeChunk{
				ID:        id,
				FilePath:  filePath,
				FuncName:  funcName,
				StartLine: startLine,
				EndLine:   endLine,
				Content:   funcContent,
				Language:  "python",
			})
		}
	}

	return chunks, nil
}
