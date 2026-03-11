package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type ContractRestAPI struct {
	transport  *common.RestTransport
	AccountApi *AccountAPIService
	MarketApi  *MarketAPIService
	TradeApi   *TradeAPIService
}

func NewContractRestAPI(configuration *common.ConfigurationRestAPI) *ContractRestAPI {
	transport := common.NewRestTransport(configuration, Operations)
	return &ContractRestAPI{
		transport:  transport,
		AccountApi: NewAccountAPIService(transport),
		MarketApi:  NewMarketAPIService(transport),
		TradeApi:   NewTradeAPIService(transport),
	}
}

func (api *ContractRestAPI) ExecuteOperation(operationID string, request map[string]any) (*common.ApiResponse, error) {
	return api.transport.Execute(operationID, request)
}
