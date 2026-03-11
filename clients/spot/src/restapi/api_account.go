package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type AccountAPIService struct {
	*BaseAPIService
}

func NewAccountAPIService(transport *common.RestTransport) *AccountAPIService {
	return &AccountAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *AccountAPIService) GetAccountBalance(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAccountBalance", request)
}

func (service *AccountAPIService) GetBillRecords(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getBillRecords", request)
}

func (service *AccountAPIService) GetFundingBillRecords(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getFundingBillRecords", request)
}

func (service *AccountAPIService) GetTransferRecords(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getTransferRecords", request)
}
