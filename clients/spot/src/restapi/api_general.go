package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type GeneralAPIService struct {
	*BaseAPIService
}

func NewGeneralAPIService(transport *common.RestTransport) *GeneralAPIService {
	return &GeneralAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *GeneralAPIService) GetCoins(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getCoins", request)
}

func (service *GeneralAPIService) GetExchangeInfo(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getExchangeInfo", request)
}

func (service *GeneralAPIService) GetServerTime(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getServerTime", request)
}

func (service *GeneralAPIService) Ping(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("ping", request)
}
