package websocketapi

import "github.com/weex-labs/weex-connector-go/clients/common"

type SpotWebsocketAPI struct {
	configuration *common.ConfigurationWebSocketAPI
	client        *common.BaseWebSocketClient
}

func NewSpotWebsocketAPI(configuration *common.ConfigurationWebSocketAPI) *SpotWebsocketAPI {
	api := &SpotWebsocketAPI{configuration: configuration}
	api.client = common.NewBaseWebSocketClient(configuration.StreamURL, configuration.Timeout, configuration.ReconnectDelay, api.headers)
	return api
}

func (api *SpotWebsocketAPI) headers() (map[string]string, error) {
	headers := map[string]string{"User-Agent": api.configuration.UserAgent}
	if api.configuration.APIKey != "" && api.configuration.APISecret != "" && api.configuration.Passphrase != "" {
		timestamp := common.MakeTimestamp()
		signature, err := common.SignWebSocketPrivate(api.configuration.APISecret, timestamp, "/v3/ws/private")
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

func (api *SpotWebsocketAPI) Connect() error { return api.client.Connect() }
func (api *SpotWebsocketAPI) Subscribe(channel string) error {
	return api.client.SubscribeChannel(channel)
}
func (api *SpotWebsocketAPI) Unsubscribe(channel string) error {
	return api.client.UnsubscribeChannel(channel)
}
func (api *SpotWebsocketAPI) Receive() (any, error) { return api.client.Receive() }
func (api *SpotWebsocketAPI) Close()                { api.client.Close() }

func (api *SpotWebsocketAPI) SubscribeAccount() error {
	return api.Subscribe("account")
}

func (api *SpotWebsocketAPI) SubscribeOrders() error {
	return api.Subscribe("orders")
}

func (api *SpotWebsocketAPI) SubscribeFill() error {
	return api.Subscribe("fill")
}
