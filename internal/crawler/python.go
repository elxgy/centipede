package crawler

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/Cabritto-Corps/centipede/pkg/types"
	"github.com/google/uuid"
	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

type PythonParser struct{}

func (p *PythonParser) Parse(filePath string) ([]types.Chunk, error) {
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

	var chunks []types.Chunk
	var funcNodes []*sitter.Node

	// Find all function definitions
	funcQuery, err := sitter.NewQuery([]byte(`(function_definition) @function`), python.GetLanguage())
	if err != nil {
		return nil, err
	}
	qc := sitter.NewQueryCursor()
	qc.Exec(funcQuery, tree.RootNode())
	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}
		funcNodes = append(funcNodes, m.Captures[0].Node)
	}

	// Create CodeChunks
	for _, funcNode := range funcNodes {
		nameNode := funcNode.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		funcName := nameNode.Content(content)
		startLine := int(funcNode.StartPoint().Row) + 1
		endLine := int(funcNode.EndPoint().Row) + 1
		funcContent := funcNode.Content(content)

		functionsCalled := extractPythonFunctionCalls(funcNode, content)

		id := fmt.Sprintf("%s:%s@%d", filePath, funcName, startLine)
		codeChunk := &types.CodeChunk{
			ID:              id,
			FilePath:        filePath,
			FuncName:        funcName,
			StartLine:       startLine,
			EndLine:         endLine,
			Content:         funcContent,
			FunctionsCalled: functionsCalled,
			Language:        "python",
			IndexedAt:       time.Now(),
		}
		chunks = append(chunks, codeChunk)
	}

	// Create ContextChunk
	imports := extractPythonImports(tree.RootNode(), content)
	contextContent := getPythonContextContent(content, funcNodes)

	contextChunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     "python",
		Content:      string(contextContent),
		Imports:      imports,
		IndexedAt:    time.Now(),
	}
	chunks = append(chunks, contextChunk)

	return chunks, nil
}

func getPythonContextContent(fileContent []byte, funcNodes []*sitter.Node) []byte {
	if len(funcNodes) == 0 {
		return fileContent
	}

	type span struct{ start, end uint32 }
	var funcSpans []span
	for _, node := range funcNodes {
		funcSpans = append(funcSpans, span{start: node.StartByte(), end: node.EndByte()})
	}

	sort.Slice(funcSpans, func(i, j int) bool {
		return funcSpans[i].start < funcSpans[j].start
	})

	var contextBytes bytes.Buffer
	var lastEnd uint32 = 0
	for _, s := range funcSpans {
		if s.start > lastEnd {
			contextBytes.Write(fileContent[lastEnd:s.start])
		}
		lastEnd = s.end
	}

	if lastEnd < uint32(len(fileContent)) {
		contextBytes.Write(fileContent[lastEnd:])
	}

	return contextBytes.Bytes()
}

func extractPythonImports(root *sitter.Node, content []byte) []string {
	var imports []string
	seen := make(map[string]bool)

	importQuery, err := sitter.NewQuery([]byte(`
		(import_statement name: (dotted_name) @import)
		(import_from_statement 
			module_name: (dotted_name) @from_import
			name: (dotted_name (identifier) @name)*)
	`), python.GetLanguage())
	if err != nil {
		return imports
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(importQuery, root)

	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}
		m = qc.FilterPredicates(m, content)

		var importName string
		for _, c := range m.Captures {
			captureName := importQuery.CaptureNameForId(c.Index)
			if captureName == "import" || captureName == "from_import" {
				importName = c.Node.Content(content)
				if !seen[importName] {
					imports = append(imports, importName)
					seen[importName] = true
				}
			}
		}
	}
	return imports
}

func extractPythonFunctionCalls(funcNode *sitter.Node, content []byte) []string {
	var calls []string
	seen := make(map[string]bool)

	callQuery, err := sitter.NewQuery([]byte(`
		(call
			function: (attribute
				object: [ (identifier) (attribute) ] @object
				attribute: (identifier) @method)
		)
		(call
			function: (identifier) @function_name
		)
	`), python.GetLanguage())
	if err != nil {
		return calls
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(callQuery, funcNode)

	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}
		m = qc.FilterPredicates(m, content)

		var funcName, objName, methodName string
		for _, c := range m.Captures {
			captureName := callQuery.CaptureNameForId(c.Index)
			switch captureName {
			case "function_name":
				funcName = c.Node.Content(content)
			case "object":
				objName = c.Node.Content(content)
			case "method":
				methodName = c.Node.Content(content)
			}
		}

		var call string
		if objName != "" && methodName != "" {
			call = objName + "." + methodName
		} else if funcName != "" {
			call = funcName
		}

		if call != "" && !seen[call] {
			calls = append(calls, call)
			seen[call] = true
		}
	}

	return calls
}
