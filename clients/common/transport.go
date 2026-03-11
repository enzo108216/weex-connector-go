package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type RestTransport struct {
	configuration *ConfigurationRestAPI
	operations    map[string]Operation
	client        *http.Client
}

func NewRestTransport(configuration *ConfigurationRestAPI, operations map[string]Operation) *RestTransport {
	resolved := configuration
	if resolved == nil {
		resolved = NewConfigurationRestAPI()
	}
	client := resolved.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: resolved.Timeout}
	}
	return &RestTransport{configuration: resolved, operations: operations, client: client}
}

func (transport *RestTransport) Execute(operationID string, request map[string]any) (*ApiResponse, error) {
	operation, ok := transport.operations[operationID]
	if !ok {
		return nil, &ClientError{BaseError: BaseError{Message: fmt.Sprintf("unknown operation: %s", operationID), OperationID: operationID}}
	}
	payload := cloneMap(request)
	query, body, headers, err := transport.splitRequest(operation, payload)
	if err != nil {
		return nil, err
	}
	return transport.request(operationID, operation, query, body, headers)
}

func (transport *RestTransport) splitRequest(operation Operation, request map[string]any) (map[string]any, any, map[string]string, error) {
	headers := toStringMap(request["headers"])
	if _, hasQuery := request["query"]; hasQuery || hasKey(request, "body") {
		return toAnyMap(request["query"]), request["body"], headers, nil
	}
	queryFields := map[string]struct{}{}
	for _, field := range operation.QueryFields {
		queryFields[field] = struct{}{}
	}
	bodyFields := map[string]struct{}{}
	for _, field := range operation.BodyFields {
		bodyFields[field] = struct{}{}
	}
	query := map[string]any{}
	body := map[string]any{}
	for key, value := range request {
		if key == "headers" || key == "query" || key == "body" || value == nil {
			continue
		}
		if _, ok := bodyFields[key]; ok {
			body[key] = value
		} else if _, ok := queryFields[key]; ok {
			query[key] = value
		} else if len(bodyFields) > 0 {
			body[key] = value
		} else {
			query[key] = value
		}
	}
	var bodyValue any
	if len(body) > 0 {
		bodyValue = body
	}
	return query, bodyValue, headers, nil
}

func (transport *RestTransport) request(operationID string, operation Operation, query map[string]any, body any, headers map[string]string) (*ApiResponse, error) {
	method := strings.ToUpper(operation.Method)
	basePath := strings.TrimRight(transport.configuration.BasePath, "/")
	if basePath == "" {
		return nil, &ClientError{BaseError: BaseError{Message: "ConfigurationRestAPI.BasePath is not set", OperationID: operationID}}
	}
	queryString, err := BuildQuery(query)
	if err != nil {
		return nil, err
	}
	bodyText, err := CompactJSON(body)
	if err != nil {
		return nil, err
	}
	requestHeaders := map[string]string{"Content-Type": "application/json"}
	for key, value := range transport.configuration.BaseHeaders {
		requestHeaders[key] = value
	}
	for key, value := range headers {
		requestHeaders[key] = value
	}
	if transport.configuration.UserAgent != "" {
		if _, exists := requestHeaders["User-Agent"]; !exists {
			requestHeaders["User-Agent"] = transport.configuration.UserAgent
		}
	}
	if operation.Auth {
		if strings.TrimSpace(transport.configuration.APIKey) == "" {
			return nil, &RequiredError{BaseError: BaseError{Message: "missing API key for authenticated request", OperationID: operationID}, Field: "api_key"}
		}
		if strings.TrimSpace(transport.configuration.APISecret) == "" {
			return nil, &RequiredError{BaseError: BaseError{Message: "missing API secret for authenticated request", OperationID: operationID}, Field: "api_secret"}
		}
		if strings.TrimSpace(transport.configuration.Passphrase) == "" {
			return nil, &RequiredError{BaseError: BaseError{Message: "missing API passphrase for authenticated request", OperationID: operationID}, Field: "passphrase"}
		}
		timestamp := MakeTimestamp()
		signature, signErr := SignRest(transport.configuration.APISecret, timestamp, method, operation.Path, queryString, bodyText)
		if signErr != nil {
			return nil, signErr
		}
		requestHeaders["ACCESS-KEY"] = transport.configuration.APIKey
		requestHeaders["ACCESS-TIMESTAMP"] = timestamp
		requestHeaders["ACCESS-PASSPHRASE"] = transport.configuration.Passphrase
		requestHeaders["ACCESS-SIGN"] = signature
	}
	url := basePath + operation.Path
	if queryString != "" {
		url += "?" + queryString
	}
	attempts := 1
	if method == http.MethodGet {
		attempts += transport.configuration.MaxRetries
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		started := time.Now()
		var bodyReader io.Reader
		if body != nil {
			bodyReader = bytes.NewBufferString(bodyText)
		}
		requestObject, err := http.NewRequest(method, url, bodyReader)
		if err != nil {
			return nil, &ClientError{BaseError: BaseError{Message: fmt.Sprintf("failed to create request: %v", err), OperationID: operationID}}
		}
		for key, value := range requestHeaders {
			if strings.TrimSpace(value) != "" {
				requestObject.Header.Set(key, value)
			}
		}
		response, err := transport.client.Do(requestObject)
		if err != nil {
			lastErr = &NetworkError{BaseError: BaseError{Message: fmt.Sprintf("network request failed: %v", err), OperationID: operationID}}
			if attempt+1 >= attempts {
				return nil, lastErr
			}
			continue
		}
		rawBytes, readErr := io.ReadAll(response.Body)
		response.Body.Close()
		if readErr != nil {
			return nil, &ClientError{BaseError: BaseError{Message: fmt.Sprintf("failed to read response body: %v", readErr), OperationID: operationID}}
		}
		rawBody := string(rawBytes)
		parsed := parseResponseBody(rawBody)
		elapsed := time.Since(started).Milliseconds()
		if response.StatusCode >= 200 && response.StatusCode < 300 {
			return &ApiResponse{StatusCode: response.StatusCode, Headers: response.Header.Clone(), Data: parsed, RawBody: rawBody, ElapsedMs: elapsed, OperationID: operationID}, nil
		}
		return nil, classifyHTTPError(operationID, response.StatusCode, response.Header.Clone(), rawBody, parsed)
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, &ClientError{BaseError: BaseError{Message: "unknown transport failure", OperationID: operationID}}
}

func classifyHTTPError(operationID string, statusCode int, headers map[string][]string, rawBody string, parsed any) error {
	if payload, ok := parsed.(map[string]any); ok {
		if _, hasCode := payload["code"]; hasCode || payload["msg"] != nil {
			return &ApiBusinessError{BaseError: BaseError{Message: valueAsString(payload["msg"], fmt.Sprintf("HTTP %d", statusCode)), StatusCode: statusCode, Headers: headers, RawBody: rawBody, OperationID: operationID, Code: payload["code"]}}
		}
	}
	return &ClientError{BaseError: BaseError{Message: fmt.Sprintf("HTTP %d", statusCode), StatusCode: statusCode, Headers: headers, RawBody: rawBody, OperationID: operationID}}
}

func parseResponseBody(rawBody string) any {
	if strings.TrimSpace(rawBody) == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(rawBody), &decoded); err != nil {
		return rawBody
	}
	return decoded
}

func hasKey(data map[string]any, key string) bool { _, ok := data[key]; return ok }
func cloneMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	clone := make(map[string]any, len(value))
	for key, item := range value {
		clone[key] = item
	}
	return clone
}
func toAnyMap(value any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	if typed, ok := value.(map[string]any); ok {
		return cloneMap(typed)
	}
	result := map[string]any{}
	if typed, ok := value.(map[string]string); ok {
		for key, item := range typed {
			result[key] = item
		}
	}
	return result
}
func toStringMap(value any) map[string]string {
	result := map[string]string{}
	if value == nil {
		return result
	}
	switch typed := value.(type) {
	case map[string]string:
		for key, item := range typed {
			result[key] = item
		}
	case map[string]any:
		for key, item := range typed {
			result[key] = fmt.Sprint(item)
		}
	}
	return result
}
func valueAsString(value any, fallback string) string {
	if value == nil {
		return fallback
	}
	return fmt.Sprint(value)
}
