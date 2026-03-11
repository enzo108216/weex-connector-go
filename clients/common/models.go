package common

type ApiResponse struct {
	StatusCode  int                 `json:"statusCode"`
	Headers     map[string][]string `json:"headers"`
	Data        any                 `json:"data"`
	RawBody     string              `json:"rawBody"`
	ElapsedMs   int64               `json:"elapsedMs"`
	OperationID string              `json:"operationId"`
}

type Operation struct {
	Method      string
	Path        string
	Service     string
	Auth        bool
	QueryFields []string
	BodyFields  []string
}
