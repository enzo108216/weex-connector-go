package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type MarketAPIService struct {
	*BaseAPIService
}

func NewMarketAPIService(transport *common.RestTransport) *MarketAPIService {
	return &MarketAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *MarketAPIService) GetCapiV3MarketDepth(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_depth", request)
}

func (service *MarketAPIService) GetCapiV3MarketExchangeInfo(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_exchangeInfo", request)
}

func (service *MarketAPIService) GetCapiV3MarketFundingRate(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_fundingRate", request)
}

func (service *MarketAPIService) GetCapiV3MarketHistoryKlines(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_historyKlines", request)
}

func (service *MarketAPIService) GetCapiV3MarketIndexPriceKlines(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_indexPriceKlines", request)
}

func (service *MarketAPIService) GetCapiV3MarketKlines(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_klines", request)
}

func (service *MarketAPIService) GetCapiV3MarketMarkPriceKlines(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_markPriceKlines", request)
}

func (service *MarketAPIService) GetCapiV3MarketOpenInterest(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_openInterest", request)
}

func (service *MarketAPIService) GetCapiV3MarketPremiumIndex(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_premiumIndex", request)
}

func (service *MarketAPIService) GetCapiV3MarketSymbolPrice(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_symbolPrice", request)
}

func (service *MarketAPIService) GetCapiV3MarketTicker24hr(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_ticker_24hr", request)
}

func (service *MarketAPIService) GetCapiV3MarketTickerBookTicker(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_ticker_bookTicker", request)
}

func (service *MarketAPIService) GetCapiV3MarketTime(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_time", request)
}

func (service *MarketAPIService) GetCapiV3MarketTrades(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_market_trades", request)
}
