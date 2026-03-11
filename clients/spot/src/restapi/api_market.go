package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type MarketAPIService struct {
	*BaseAPIService
}

func NewMarketAPIService(transport *common.RestTransport) *MarketAPIService {
	return &MarketAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *MarketAPIService) GetBookTicker(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getBookTicker", request)
}

func (service *MarketAPIService) GetDepth(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getDepth", request)
}

func (service *MarketAPIService) GetKlines(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getKlines", request)
}

func (service *MarketAPIService) GetRecentTrades(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getRecentTrades", request)
}

func (service *MarketAPIService) GetTicker24Hr(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getTicker24Hr", request)
}

func (service *MarketAPIService) GetTickerPrice(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getTickerPrice", request)
}
