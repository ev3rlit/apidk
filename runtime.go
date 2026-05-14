package apidk

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	defaultHTTPClient = &http.Client{Timeout: 30 * time.Second}
	pathParamPattern  = regexp.MustCompile(`\{([^{}]+)\}`)
)

// Option configures a Runtime.
type Option func(*Runtime)

// WithHTTPClient overrides the HTTP client used by Call.
func WithHTTPClient(client *http.Client) Option {
	return func(runtime *Runtime) {
		if client != nil {
			runtime.httpClient = client
		}
	}
}

// WithBaseURL overrides the first server URL from the OpenAPI document.
func WithBaseURL(baseURL string) Option {
	return func(runtime *Runtime) {
		runtime.baseURL = baseURL
	}
}

// Runtime loads OpenAPI operations and can execute a minimal HTTP request.
type Runtime struct {
	baseURL       string
	httpClient    *http.Client
	operations    []Operation
	operationByID map[string]Operation
}

// Response is the raw result returned by the MVP call path.
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// Operations returns the operations discovered under paths.
func (runtime *Runtime) Operations() []Operation {
	operations := make([]Operation, len(runtime.operations))
	copy(operations, runtime.operations)
	return operations
}

// Call finds an operation by operationId and executes it with path/query params.
func (runtime *Runtime) Call(ctx context.Context, operationID string, params map[string]string) (*Response, error) {
	op, ok := runtime.operationByID[operationID]
	if !ok {
		return nil, fmt.Errorf("operation %q not found", operationID)
	}
	if runtime.baseURL == "" {
		return nil, fmt.Errorf("base URL is empty: add servers[0].url to the spec or use WithBaseURL")
	}

	requestURL, err := buildRequestURL(runtime.baseURL, op.Path, params)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, op.Method, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	res, err := runtime.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute %s %s: %w", op.Method, requestURL, err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	return &Response{
		StatusCode: res.StatusCode,
		Header:     res.Header.Clone(),
		Body:       body,
	}, nil
}

func buildRequestURL(baseURL string, pathTemplate string, params map[string]string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("parse base URL: %w", err)
	}
	if base.Scheme == "" || base.Host == "" {
		return "", fmt.Errorf("base URL must include scheme and host: %q", baseURL)
	}

	usedParams := make(map[string]struct{})
	renderedPath, escapedPath := renderPath(pathTemplate, params, usedParams)
	if missing := pathParamPattern.FindString(renderedPath); missing != "" {
		key := strings.TrimSuffix(strings.TrimPrefix(missing, "{"), "}")
		return "", fmt.Errorf("missing path parameter %q", key)
	}

	basePath := base.Path
	escapedBasePath := base.EscapedPath()
	base.Path = joinURLPath(basePath, renderedPath)
	joinedEscapedPath := joinURLPath(escapedBasePath, escapedPath)
	if joinedEscapedPath != base.EscapedPath() {
		base.RawPath = joinedEscapedPath
	}

	query := base.Query()
	keys := make([]string, 0, len(params))
	for key := range params {
		if _, used := usedParams[key]; used {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		query.Set(key, params[key])
	}
	base.RawQuery = query.Encode()

	return base.String(), nil
}

func renderPath(pathTemplate string, params map[string]string, usedParams map[string]struct{}) (string, string) {
	renderedPath := pathParamPattern.ReplaceAllStringFunc(pathTemplate, func(match string) string {
		key := strings.TrimSuffix(strings.TrimPrefix(match, "{"), "}")
		value, ok := params[key]
		if !ok {
			return match
		}
		usedParams[key] = struct{}{}
		return value
	})

	escapedPath := pathParamPattern.ReplaceAllStringFunc(pathTemplate, func(match string) string {
		key := strings.TrimSuffix(strings.TrimPrefix(match, "{"), "}")
		value, ok := params[key]
		if !ok {
			return match
		}
		return url.PathEscape(value)
	})

	return renderedPath, escapedPath
}

func joinURLPath(basePath string, requestPath string) string {
	if basePath == "" || basePath == "/" {
		if strings.HasPrefix(requestPath, "/") {
			return requestPath
		}
		return "/" + requestPath
	}

	return strings.TrimRight(basePath, "/") + "/" + strings.TrimLeft(requestPath, "/")
}
