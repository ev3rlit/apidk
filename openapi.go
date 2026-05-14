package apidk

import (
	"bytes"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var httpMethods = map[string]struct{}{
	"delete":  {},
	"get":     {},
	"head":    {},
	"options": {},
	"patch":   {},
	"post":    {},
	"put":     {},
	"trace":   {},
}

var methodOrder = []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"}

type openAPIDocument struct {
	OpenAPI string                          `json:"openapi" yaml:"openapi"`
	Servers []serverSpec                    `json:"servers" yaml:"servers"`
	Paths   map[string]map[string]yaml.Node `json:"paths" yaml:"paths"`
}

type serverSpec struct {
	URL string `json:"url" yaml:"url"`
}

type operationDoc struct {
	OperationID string `json:"operationId" yaml:"operationId"`
	Summary     string `json:"summary" yaml:"summary"`
}

// Operation is the small operation surface exposed by apidk's MVP runtime.
type Operation struct {
	OperationID string
	Method      string
	Path        string
	Summary     string
}

// Load reads an OpenAPI 3.x YAML or JSON file from disk.
func Load(path string, opts ...Option) (*Runtime, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read spec: %w", err)
	}

	runtime, err := Parse(data, opts...)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	return runtime, nil
}

// Parse creates a runtime from OpenAPI 3.x YAML or JSON bytes.
func Parse(data []byte, opts ...Option) (*Runtime, error) {
	var doc openAPIDocument
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(false)
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode OpenAPI document: %w", err)
	}

	if !strings.HasPrefix(doc.OpenAPI, "3.") {
		return nil, fmt.Errorf("unsupported OpenAPI version %q: only 3.x is supported", doc.OpenAPI)
	}
	if len(doc.Paths) == 0 {
		return nil, fmt.Errorf("OpenAPI document has no paths")
	}

	runtime := &Runtime{
		httpClient:    defaultHTTPClient,
		operationByID: make(map[string]Operation),
	}

	operations, err := collectOperations(doc.Paths)
	if err != nil {
		return nil, err
	}
	runtime.operations = operations

	if len(doc.Servers) > 0 {
		runtime.baseURL = doc.Servers[0].URL
	}

	for _, opt := range opts {
		opt(runtime)
	}

	for _, op := range runtime.operations {
		if op.OperationID == "" {
			continue
		}
		if _, exists := runtime.operationByID[op.OperationID]; exists {
			return nil, fmt.Errorf("duplicate operationId %q", op.OperationID)
		}
		runtime.operationByID[op.OperationID] = op
	}

	return runtime, nil
}

func collectOperations(paths map[string]map[string]yaml.Node) ([]Operation, error) {
	pathNames := make([]string, 0, len(paths))
	for pathName := range paths {
		pathNames = append(pathNames, pathName)
	}
	sort.Strings(pathNames)

	var operations []Operation
	for _, pathName := range pathNames {
		pathItem := paths[pathName]
		seen := make(map[string]struct{})
		for _, method := range methodOrder {
			node, ok := pathItem[method]
			if !ok {
				continue
			}
			op, err := decodeOperation(pathName, method, node)
			if err != nil {
				return nil, err
			}
			seen[method] = struct{}{}
			operations = append(operations, Operation{
				OperationID: op.OperationID,
				Method:      strings.ToUpper(method),
				Path:        pathName,
				Summary:     op.Summary,
			})
		}

		var extraMethods []string
		for method := range pathItem {
			normalizedMethod := strings.ToLower(method)
			if _, ok := httpMethods[normalizedMethod]; !ok {
				continue
			}
			if _, ok := seen[normalizedMethod]; ok {
				continue
			}
			extraMethods = append(extraMethods, normalizedMethod)
		}
		sort.Strings(extraMethods)
		for _, method := range extraMethods {
			node := pathItem[method]
			op, err := decodeOperation(pathName, method, node)
			if err != nil {
				return nil, err
			}
			operations = append(operations, Operation{
				OperationID: op.OperationID,
				Method:      strings.ToUpper(method),
				Path:        pathName,
				Summary:     op.Summary,
			})
		}
	}

	return operations, nil
}

func decodeOperation(pathName string, method string, node yaml.Node) (operationDoc, error) {
	var op operationDoc
	if err := node.Decode(&op); err != nil {
		return operationDoc{}, fmt.Errorf("decode operation %s %s: %w", strings.ToUpper(method), pathName, err)
	}
	return op, nil
}
