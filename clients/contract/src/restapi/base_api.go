package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type BaseAPIService struct {
	transport *common.RestTransport
}

func (service *BaseAPIService) execute(operationID string, request map[string]any) (*common.ApiResponse, error) {
	return service.transport.Execute(operationID, request)
}
