package websocketstreams

import (
	"fmt"

	"github.com/weex-labs/weex-connector-go/clients/common"
)

type ContractWebsocketStreams struct {
	configuration *common.ConfigurationWebSocketStreams
	client        *common.BaseWebSocketClient
}

func NewContractWebsocketStreams(configuration *common.ConfigurationWebSocketStreams) *ContractWebsocketStreams {
	api := &ContractWebsocketStreams{configuration: configuration}
	api.client = common.NewBaseWebSocketClient(configuration.StreamURL, configuration.Timeout, configuration.ReconnectDelay, api.headers)
	return api
}

func (api *ContractWebsocketStreams) headers() (map[string]string, error) {
	return map[string]string{"User-Agent": api.configuration.UserAgent}, nil
}
func (api *ContractWebsocketStreams) Connect() error { return api.client.Connect() }
func (api *ContractWebsocketStreams) Subscribe(channel string) error {
	return api.client.SubscribeChannel(channel)
}
func (api *ContractWebsocketStreams) Unsubscribe(channel string) error {
	return api.client.UnsubscribeChannel(channel)
}
func (api *ContractWebsocketStreams) Receive() (any, error) { return api.client.Receive() }
func (api *ContractWebsocketStreams) Close()                { api.client.Close() }

func (api *ContractWebsocketStreams) SubscribeTicker(contractID string) error {
	return api.Subscribe("ticker." + contractID)
}

func (api *ContractWebsocketStreams) SubscribeTrades(contractID string) error {
	return api.Subscribe("trades." + contractID)
}

func (api *ContractWebsocketStreams) SubscribeDepth(contractID string, level int) error {
	return api.Subscribe(fmt.Sprintf("depth.%s.%d", contractID, level))
}

func (api *ContractWebsocketStreams) SubscribeKline(contractID string, interval string, priceType string) error {
	return api.Subscribe(fmt.Sprintf("kline.%s.%s.%s", priceType, contractID, interval))
}
