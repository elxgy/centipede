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

			// Extract function calls from the function body
			functionsCalled := extractPythonFunctionCalls(funcNode, content)

			id := fmt.Sprintf("%s:%s@%d", filePath, funcName, startLine)
			chunks = append(chunks, &types.CodeChunk{
				ID:              id,
				FilePath:        filePath,
				FuncName:        funcName,
				StartLine:       startLine,
				EndLine:         endLine,
				Content:         funcContent,
				FunctionsCalled: functionsCalled,
				Language:        "python",
			})
		}
	}

	return chunks, nil
}

// extractPythonFunctionCalls extracts function calls from a Python function
func extractPythonFunctionCalls(funcNode *sitter.Node, content []byte) []string {
	var calls []string
	seen := make(map[string]bool)

	// Query for function calls within the function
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

		// Handle different types of calls
		if funcName != "" && moduleName != "" {
			// Module function call (e.g., os.path.join)
			qualifiedName := moduleName + "." + funcName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			// Also add simple function name
			if !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		} else if objName != "" && methodName != "" {
			// Method call (e.g., obj.method)
			qualifiedName := objName + "." + methodName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			// Also add simple method name
			if !seen[methodName] {
				calls = append(calls, methodName)
				seen[methodName] = true
			}
		} else if nestedObj != "" && methodName != "" {
			// Chained method call - extract the nested object content
			nestedContent := nestedObj
			qualifiedName := nestedContent + "." + methodName
			if !seen[qualifiedName] {
				calls = append(calls, qualifiedName)
				seen[qualifiedName] = true
			}
			// Also add simple method name
			if !seen[methodName] {
				calls = append(calls, methodName)
				seen[methodName] = true
			}
		} else if funcName != "" {
			// Simple function call
			if !seen[funcName] {
				calls = append(calls, funcName)
				seen[funcName] = true
			}
		}
	}

	return calls
}
