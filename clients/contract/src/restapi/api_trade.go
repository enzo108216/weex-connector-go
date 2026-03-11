package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type TradeAPIService struct {
	*BaseAPIService
}

func NewTradeAPIService(transport *common.RestTransport) *TradeAPIService {
	return &TradeAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *TradeAPIService) DeleteCapiV3AlgoOpenOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("delete_capi_v3_algoOpenOrders", request)
}

func (service *TradeAPIService) DeleteCapiV3AlgoOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("delete_capi_v3_algoOrder", request)
}

func (service *TradeAPIService) DeleteCapiV3AllOpenOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("delete_capi_v3_allOpenOrders", request)
}

func (service *TradeAPIService) DeleteCapiV3BatchOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("delete_capi_v3_batchOrders", request)
}

func (service *TradeAPIService) DeleteCapiV3Order(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("delete_capi_v3_order", request)
}

func (service *TradeAPIService) GetCapiV3AllAlgoOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_allAlgoOrders", request)
}

func (service *TradeAPIService) GetCapiV3OpenAlgoOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_openAlgoOrders", request)
}

func (service *TradeAPIService) GetCapiV3OpenOrders(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_openOrders", request)
}

func (service *TradeAPIService) GetCapiV3Order(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_order", request)
}

func (service *TradeAPIService) GetCapiV3OrderHistory(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_order_history", request)
}

func (service *TradeAPIService) GetCapiV3UserTrades(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_userTrades", request)
}

func (service *TradeAPIService) PostCapiV3AlgoOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_algoOrder", request)
}

func (service *TradeAPIService) PostCapiV3ClosePositions(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_closePositions", request)
}

func (service *TradeAPIService) PostCapiV3ModifyTpSlOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_modifyTpSlOrder", request)
}

func (service *TradeAPIService) PostCapiV3Order(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_order", request)
}

func (service *TradeAPIService) PostCapiV3PlaceTpSlOrder(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_placeTpSlOrder", request)
}
