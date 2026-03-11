package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type SpotRestAPI struct {
	transport  *common.RestTransport
	GeneralApi *GeneralAPIService
	MarketApi  *MarketAPIService
	TradeApi   *TradeAPIService
	AccountApi *AccountAPIService
	RebateApi  *RebateAPIService
}

func NewSpotRestAPI(configuration *common.ConfigurationRestAPI) *SpotRestAPI {
	transport := common.NewRestTransport(configuration, Operations)
	return &SpotRestAPI{
		transport:  transport,
		GeneralApi: NewGeneralAPIService(transport),
		MarketApi:  NewMarketAPIService(transport),
		TradeApi:   NewTradeAPIService(transport),
		AccountApi: NewAccountAPIService(transport),
		RebateApi:  NewRebateAPIService(transport),
	}
}

func (api *SpotRestAPI) ExecuteOperation(operationID string, request map[string]any) (*common.ApiResponse, error) {
	return api.transport.Execute(operationID, request)
}
