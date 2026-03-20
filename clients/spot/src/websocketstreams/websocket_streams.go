package websocketstreams

import (
	"fmt"

	"github.com/weex-labs/weex-connector-go/clients/common"
)

type SpotWebsocketStreams struct {
	configuration *common.ConfigurationWebSocketStreams
	client        *common.BaseWebSocketClient
}

func NewSpotWebsocketStreams(configuration *common.ConfigurationWebSocketStreams) *SpotWebsocketStreams {
	api := &SpotWebsocketStreams{configuration: configuration}
	api.client = common.NewBaseWebSocketClient(configuration.StreamURL, configuration.Timeout, configuration.ReconnectDelay, api.headers)
	return api
}

func (api *SpotWebsocketStreams) headers() (map[string]string, error) {
	return map[string]string{"User-Agent": api.configuration.UserAgent}, nil
}
func (api *SpotWebsocketStreams) Connect() error { return api.client.Connect() }
func (api *SpotWebsocketStreams) Subscribe(channel string) error {
	return api.client.SubscribeChannel(channel)
}
func (api *SpotWebsocketStreams) Unsubscribe(channel string) error {
	return api.client.UnsubscribeChannel(channel)
}
func (api *SpotWebsocketStreams) Receive() (any, error) { return api.client.Receive() }
func (api *SpotWebsocketStreams) Close()                { api.client.Close() }

func (api *SpotWebsocketStreams) SubscribeTicker(symbol string) error {
	return api.Subscribe(symbol + "@ticker")
}

func (api *SpotWebsocketStreams) SubscribeBookTicker(symbol string) error {
	return api.Subscribe(symbol + "@bookTicker")
}

func (api *SpotWebsocketStreams) SubscribeTrades(symbol string) error {
	return api.Subscribe(symbol + "@trade")
}

func (api *SpotWebsocketStreams) SubscribeDepth(symbol string, level int) error {
	return api.Subscribe(fmt.Sprintf("%s@depth%d", symbol, level))
}

func (api *SpotWebsocketStreams) SubscribeKline(symbol string, interval string, priceType string) error {
	return api.Subscribe(fmt.Sprintf("%s@kline_%s_%s", symbol, interval, priceType))
}
