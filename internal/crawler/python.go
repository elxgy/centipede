package crawler

import (
	"context"
	"fmt"
	"os"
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

	// Extract file-level context
	imports := extractPythonImports(tree.RootNode(), content)
	contextChunk := &types.ContextChunk{
		ID:           uuid.New().String(),
		FilePath:     filePath,
		Language:     "python",
		Content:      string(content), // Simple approach for now
		Imports:      imports,
		IndexedAt:    time.Now(),
	}
	chunks = append(chunks, contextChunk)

	// Extract functions
	funcQuery, err := sitter.NewQuery([]byte(`
		(function_definition
			name: (identifier) @name)
			@function
	`), python.GetLanguage())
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
		m = qc.FilterPredicates(m, content)

		var funcName string
		var funcNode *sitter.Node

		for _, c := range m.Captures {
			captureName := funcQuery.CaptureNameForId(c.Index)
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
	}

	return chunks, nil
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
		; Simple function calls
		(call
			function: (identifier) @function_name)
		
		; Method calls on objects (obj.method())
		(call
			function: (attribute
				object: (identifier) @object
				attribute: (identifier) @method))
		
		; Chained method calls (obj.attr.method())
		(call
			function: (attribute
				object: (attribute) @nested_object
				attribute: (identifier) @method))
		
		; Module function calls (module.function())
		(call
			function: (attribute
				object: (identifier) @module
				attribute: (identifier) @function))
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

		var funcName string
		var objName string
		var methodName string
		var moduleName string
		var nestedObj string

		for _, c := range m.Captures {
			captureName := callQuery.CaptureNameForId(c.Index)
			switch captureName {
			case "function_name":
				funcName = c.Node.Content(content)
			case "object":
				objName = c.Node.Content(content)
			case "method":
				methodName = c.Node.Content(content)
			case "module":
				moduleName = c.Node.Content(content)
			case "function":
				funcName = c.Node.Content(content)
			case "nested_object":
				nestedObj = c.Node.Content(content)
			}
		}

		if funcName != "" && moduleName != "" {
			qualifiedName := moduleName + "." + funcName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			if !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		} else if objName != "" && methodName != "" {
			qualifiedName := objName + "." + methodName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			if !seen[methodName] {
				calls = append(calls, methodName)
				seen[methodName] = true
			}
		} else if nestedObj != "" && methodName != "" {
			nestedContent := nestedObj
			qualifiedName := nestedContent + "." + methodName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			if !seen[methodName] {
				calls = append(calls, methodName)
				seen[methodName] = true
			}
		} else if funcName != "" {
			if !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		}
	}

	return calls
}