package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type TradeAPIService struct {
	*BaseAPIService
}

func NewTradeAPIService(transport *common.RestTransport) *TradeAPIService {
	return &TradeAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *TradeAPIService) CancelBatchOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("cancelBatchOrders", request)
}

func (service *TradeAPIService) CancelOpenOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("cancelOpenOrders", request)
}

func (service *TradeAPIService) CancelOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("cancelOrder", request)
}

func (service *TradeAPIService) GetAllOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAllOrders", request)
}

func (service *TradeAPIService) GetMyTrades(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getMyTrades", request)
}

func (service *TradeAPIService) GetOpenOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getOpenOrders", request)
}

func (service *TradeAPIService) GetOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getOrder", request)
}

func (service *TradeAPIService) PlaceOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("placeOrder", request)
}
