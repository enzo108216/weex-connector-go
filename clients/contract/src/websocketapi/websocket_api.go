package websocketapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type ContractWebsocketAPI struct {
	configuration *common.ConfigurationWebSocketAPI
	client        *common.BaseWebSocketClient
}

func NewContractWebsocketAPI(configuration *common.ConfigurationWebSocketAPI) *ContractWebsocketAPI {
	api := &ContractWebsocketAPI{configuration: configuration}
	api.client = common.NewBaseWebSocketClient(configuration.StreamURL, configuration.Timeout, configuration.ReconnectDelay, api.headers)
	return api
}

func (api *ContractWebsocketAPI) headers() (map[string]string, error) {
	headers := map[string]string{"User-Agent": api.configuration.UserAgent}
	if api.configuration.APIKey != "" && api.configuration.APISecret != "" && api.configuration.Passphrase != "" {
		timestamp := common.MakeTimestamp()
		signature, err := common.SignWebSocketPrivate(api.configuration.APISecret, timestamp, "/v2/ws/private")
		if err != nil {
			return nil, err
		}
		headers["ACCESS-KEY"] = api.configuration.APIKey
		headers["ACCESS-TIMESTAMP"] = timestamp
		headers["ACCESS-PASSPHRASE"] = api.configuration.Passphrase
		headers["ACCESS-SIGN"] = signature
	}
	return headers, nil
}

func (api *ContractWebsocketAPI) Connect() error { return api.client.Connect() }
func (api *ContractWebsocketAPI) Subscribe(channel string) error {
	return api.client.SubscribeChannel(channel)
}
func (api *ContractWebsocketAPI) Unsubscribe(channel string) error {
	return api.client.UnsubscribeChannel(channel)
}
func (api *ContractWebsocketAPI) Receive() (any, error) { return api.client.Receive() }
func (api *ContractWebsocketAPI) Close()                { api.client.Close() }

func (api *ContractWebsocketAPI) SubscribeAccount() error {
	return api.Subscribe("account")
}

func (api *ContractWebsocketAPI) SubscribePositions() error {
	return api.Subscribe("positions")
}

func (api *ContractWebsocketAPI) SubscribeOrders() error {
	return api.Subscribe("orders")
}

func (api *ContractWebsocketAPI) SubscribeFill() error {
	return api.Subscribe("fill")
}
