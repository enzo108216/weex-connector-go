package restapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type AccountAPIService struct {
	*BaseAPIService
}

func NewAccountAPIService(transport *common.RestTransport) *AccountAPIService {
	return &AccountAPIService{BaseAPIService: &BaseAPIService{transport: transport}}
}

func (service *AccountAPIService) GetCapiV3AccountAccountConfig(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_accountConfig", request)
}

func (service *AccountAPIService) GetCapiV3AccountBalance(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_balance", request)
}

func (service *AccountAPIService) GetCapiV3AccountCommissionRate(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_commissionRate", request)
}

func (service *AccountAPIService) GetCapiV3AccountPositionAllPosition(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_position_allPosition", request)
}

func (service *AccountAPIService) GetCapiV3AccountPositionSinglePosition(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_position_singlePosition", request)
}

func (service *AccountAPIService) GetCapiV3AccountSymbolConfig(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("get_capi_v3_account_symbolConfig", request)
}

func (service *AccountAPIService) PostCapiV3AccountIncome(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_account_income", request)
}

func (service *AccountAPIService) PostCapiV3AccountLeverage(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_account_leverage", request)
}

func (service *AccountAPIService) PostCapiV3AccountMarginType(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_account_marginType", request)
}

func (service *AccountAPIService) PostCapiV3AccountModifyAutoAppendMargin(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_account_modifyAutoAppendMargin", request)
}

func (service *AccountAPIService) PostCapiV3AccountPositionMargin(request map[string]any) (*common.ApiResponse, error) {
	return service.execute("post_capi_v3_account_positionMargin", request)
}
