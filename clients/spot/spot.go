package weexspot

import (
	"fmt"
	"runtime"

	"github.com/weex-labs/weex-connector-go/clients/common"
	"github.com/weex-labs/weex-connector-go/clients/spot/src/restapi"
	"github.com/weex-labs/weex-connector-go/clients/spot/src/websocketapi"
	"github.com/weex-labs/weex-connector-go/clients/spot/src/websocketstreams"
)

const (
	RESTAPIProdURL   = "https://api-spot.weex.com"
	WSAPIProdURL     = "wss://ws-spot.weex.com/v3/ws/private"
	WSStreamsProdURL = "wss://ws-spot.weex.com/v3/ws/public"
	VERSION          = "0.1.0"
)

type clientOptions struct {
	restConfig      *common.ConfigurationRestAPI
	wsAPIConfig     *common.ConfigurationWebSocketAPI
	wsStreamsConfig *common.ConfigurationWebSocketStreams
}

type ClientOption func(*clientOptions)

func WithRestAPI(config *common.ConfigurationRestAPI) ClientOption {
	return func(options *clientOptions) { options.restConfig = config }
}

func WithWebsocketAPI(config *common.ConfigurationWebSocketAPI) ClientOption {
	return func(options *clientOptions) { options.wsAPIConfig = config }
}

func WithWebsocketStreams(config *common.ConfigurationWebSocketStreams) ClientOption {
	return func(options *clientOptions) { options.wsStreamsConfig = config }
}

type WeexSpotClient struct {
	RestApi          *restapi.SpotRestAPI
	WebsocketAPI     *websocketapi.SpotWebsocketAPI
	WebsocketStreams *websocketstreams.SpotWebsocketStreams
}

func defaultUserAgent() string {
	return fmt.Sprintf("weex-spot-sdk/"+VERSION+" (Go/%s; %s; %s)", runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func NewWeexSpotClient(options ...ClientOption) *WeexSpotClient {
	resolved := &clientOptions{}
	for _, option := range options {
		option(resolved)
	}
	restConfig := resolved.restConfig
	if restConfig == nil {
		restConfig = common.NewConfigurationRestAPI()
	}
	if restConfig.UserAgent == "" {
		restConfig.UserAgent = defaultUserAgent()
	}
	if restConfig.BasePath == "" {
		restConfig.BasePath = RESTAPIProdURL
	}
	wsAPIConfig := resolved.wsAPIConfig
	if wsAPIConfig == nil {
		wsAPIConfig = common.NewConfigurationWebSocketAPI()
	}
	if wsAPIConfig.UserAgent == "" {
		wsAPIConfig.UserAgent = defaultUserAgent()
	}
	if wsAPIConfig.StreamURL == "" {
		wsAPIConfig.StreamURL = WSAPIProdURL
	}
	wsStreamsConfig := resolved.wsStreamsConfig
	if wsStreamsConfig == nil {
		wsStreamsConfig = common.NewConfigurationWebSocketStreams()
	}
	if wsStreamsConfig.UserAgent == "" {
		wsStreamsConfig.UserAgent = defaultUserAgent()
	}
	if wsStreamsConfig.StreamURL == "" {
		wsStreamsConfig.StreamURL = WSStreamsProdURL
	}
	return &WeexSpotClient{RestApi: restapi.NewSpotRestAPI(restConfig), WebsocketAPI: websocketapi.NewSpotWebsocketAPI(wsAPIConfig), WebsocketStreams: websocketstreams.NewSpotWebsocketStreams(wsStreamsConfig)}
}

func NewWeexSpotClientFromEnv(envPrefix string) *WeexSpotClient {
	return NewWeexSpotClient(
		WithRestAPI(common.NewConfigurationRestAPIFromEnv(envPrefix, "WEEX_BASE_URL")),
		WithWebsocketAPI(common.NewConfigurationWebSocketAPIFromEnv(envPrefix, "WEEX_WS_PRIVATE_URL")),
		WithWebsocketStreams(common.NewConfigurationWebSocketStreamsFromEnv("WEEX_WS_PUBLIC_URL")),
	)
}
