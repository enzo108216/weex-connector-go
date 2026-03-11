package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/weex-labs/weex-connector-go/clients/common"
	weexcontract "github.com/weex-labs/weex-connector-go/clients/contract"
)

func parseArgs(args []string) map[string]string {
	parsed := map[string]string{}
	for index := 0; index < len(args); index++ {
		key := args[index]
		if !strings.HasPrefix(key, "--") {
			continue
		}
		value := ""
		if index+1 < len(args) {
			value = args[index+1]
			index++
		}
		parsed[strings.TrimPrefix(key, "--")] = value
	}
	return parsed
}

func isTruthy(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func includeSensitiveOutput(arguments map[string]string) bool {
	if cliValue, ok := arguments["include-sensitive-output"]; ok {
		return isTruthy(cliValue)
	}
	return isTruthy(os.Getenv("WEEX_LIVE_CLI_INCLUDE_SENSITIVE"))
}

func main() {
	arguments := parseArgs(os.Args[1:])
	operationID := arguments["operation"]
	requestJSON := arguments["request-json"]
	authProfile := arguments["auth-profile"]
	showSensitiveOutput := includeSensitiveOutput(arguments)
	request := map[string]any{}
	if strings.TrimSpace(requestJSON) != "" {
		decoder := json.NewDecoder(strings.NewReader(requestJSON))
		decoder.UseNumber()
		_ = decoder.Decode(&request)
	}
	envPrefix := "WEEX_"
	if authProfile == "partner" {
		envPrefix = "WEEX_PARTNER_"
	}
	client := weexcontract.NewWeexContractClientFromEnv(envPrefix)
	result := map[string]any{"status": nil, "raw_body": "", "response_headers": map[string][]string{}, "transport_error": ""}
	response, err := client.RestApi.ExecuteOperation(operationID, request)
	if err != nil {
		if detailed, ok := err.(common.DetailedError); ok {
			result["status"] = detailed.GetStatusCode()
			if showSensitiveOutput {
				result["raw_body"] = detailed.GetRawBody()
				result["response_headers"] = detailed.GetHeaders()
			}
		}
		result["transport_error"] = fmt.Sprintf("%T: %v", err, err)
	} else {
		result["status"] = response.StatusCode
		if showSensitiveOutput {
			result["raw_body"] = response.RawBody
			result["response_headers"] = response.Headers
		}
	}
	payload, _ := json.Marshal(result)
	fmt.Println(string(payload))
}
