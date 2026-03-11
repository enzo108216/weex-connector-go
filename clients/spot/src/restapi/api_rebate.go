package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type RebateAPIService struct {
	*BaseAPIService
}

func NewRebateAPIService(transport *common.RestTransport) *RebateAPIService {
	return &RebateAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *RebateAPIService) GetAffiliateAssets(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAffiliateAssets", request)
}

func (service *RebateAPIService) GetAffiliateCommission(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAffiliateCommission", request)
}

func (service *RebateAPIService) GetAffiliateDealData(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAffiliateDealData", request)
}

func (service *RebateAPIService) GetAffiliateUIDs(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getAffiliateUIDs", request)
}

func (service *RebateAPIService) GetChannelUserTradeAndAsset(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getChannelUserTradeAndAsset", request)
}

func (service *RebateAPIService) GetInternalWithdrawalStatus(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("getInternalWithdrawalStatus", request)
}

func (service *RebateAPIService) InternalWithdrawal(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("internalWithdrawal", request)
}

func (service *RebateAPIService) QuerySubChannelTransactions(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("querySubChannelTransactions", request)
}

func (service *RebateAPIService) VerifyReferrals(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("verifyReferrals", request)
}
