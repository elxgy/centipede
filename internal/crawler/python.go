package crawler

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/elxgy/centipede/pkg/types"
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

	imports := extractPythonImports(tree.RootNode(), content)
	moduleDocstring := extractPythonModuleDocstring(tree.RootNode(), content)
	contextContent := extractPythonModuleContext(tree.RootNode(), content)
	if moduleDocstring != "" {
		contextContent = moduleDocstring + "\n\n" + contextContent
	}
	contextChunk := &types.ContextChunk{
		ID:        uuid.New().String(),
		FilePath:  filePath,
		Language:  "python",
		Content:   contextContent,
		Imports:   imports,
		IndexedAt: time.Now(),
	}
	chunks = append(chunks, contextChunk)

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
			switch captureName {
			case "name":
				funcName = c.Node.Content(content)
			case "function":
				funcNode = c.Node
			}
		}

		if funcNode != nil && funcName != "" {
			startLine := int(funcNode.StartPoint().Row) + 1
			endLine := int(funcNode.EndPoint().Row) + 1
			funcContent := funcNode.Content(content)

			functionsCalled := extractPythonFunctionCalls(funcNode, content)
			docString := extractPythonDocstring(funcNode, content)
			className := getEnclosingClassName(funcNode, tree.RootNode(), content)
			displayFuncName := funcName
			if className != "" {
				displayFuncName = className + "." + funcName
			}

			id := fmt.Sprintf("%s:%s@%d", filePath, displayFuncName, startLine)
			codeChunk := &types.CodeChunk{
				ID:              id,
				FilePath:        filePath,
				FuncName:        displayFuncName,
				StartLine:       startLine,
				EndLine:         endLine,
				Content:         funcContent,
				FunctionsCalled: functionsCalled,
				Language:        "python",
				DocString:       docString,
				IndexedAt:       time.Now(),
			}
			chunks = append(chunks, codeChunk)
		}
	}

	return chunks, nil
}

func extractPythonModuleDocstring(root *sitter.Node, content []byte) string {
	for i := 0; i < int(root.ChildCount()); i++ {
		child := root.Child(i)
		if child.Type() == "expression_statement" {
			for j := 0; j < int(child.ChildCount()); j++ {
				expr := child.Child(j)
				if expr.Type() == "string" || expr.Type() == "concatenated_string" {
					return expr.Content(content)
				}
			}
		}
	}
	return ""
}

func extractPythonModuleContext(root *sitter.Node, content []byte) string {
	firstFuncLine := findFirstFunctionLine(root)
	lines := splitLines(content)

	endLine := len(lines)
	if firstFuncLine >= 0 && firstFuncLine < endLine {
		endLine = firstFuncLine
	}
	if endLine > 80 {
		endLine = 80
	}

	var result []string
	for i := 0; i < endLine; i++ {
		result = append(result, lines[i])
	}
	return joinLines(result)
}

func findFirstFunctionLine(root *sitter.Node) int {
	for i := 0; i < int(root.ChildCount()); i++ {
		child := root.Child(i)
		if child.Type() == "function_definition" {
			return int(child.StartPoint().Row)
		}
	}
	return -1
}

func splitLines(content []byte) []string {
	var lines []string
	var current []byte
	for _, b := range content {
		if b == '\n' {
			lines = append(lines, string(current))
			current = nil
		} else {
			current = append(current, b)
		}
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, l := range lines {
		if i > 0 {
			result += "\n"
		}
		result += l
	}
	return result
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

func extractPythonDocstring(funcNode *sitter.Node, content []byte) string {
	for i := 0; i < int(funcNode.ChildCount()); i++ {
		child := funcNode.Child(i)
		if child.Type() == "block" {
			for j := 0; j < int(child.ChildCount()); j++ {
				stmt := child.Child(j)
				if stmt.Type() == "expression_statement" {
					for k := 0; k < int(stmt.ChildCount()); k++ {
						expr := stmt.Child(k)
						if expr.Type() == "string" || expr.Type() == "concatenated_string" {
							return expr.Content(content)
						}
					}
				}
			}
			break
		}
	}
	return ""
}

func getEnclosingClassName(funcNode, root *sitter.Node, content []byte) string {
	var foundClass string
	var walk func(n *sitter.Node) bool
	walk = func(n *sitter.Node) bool {
		if n == nil {
			return true
		}
		if n.Type() == "class_definition" {
			for i := 0; i < int(n.ChildCount()); i++ {
				child := n.Child(i)
				if child.Type() == "identifier" {
					foundClass = child.Content(content)
					break
				}
			}
		}
		if nodesEqual(n, funcNode) {
			return false
		}
		for i := 0; i < int(n.ChildCount()); i++ {
			if !walk(n.Child(i)) {
				return false
			}
		}
		return true
	}
	walk(root)
	return foundClass
}

func nodesEqual(a, b *sitter.Node) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.StartByte() == b.StartByte() && a.EndByte() == b.EndByte()
}
