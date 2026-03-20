package weexcontract

import (
	"fmt"
	"runtime"

	"github.com/weex-labs/weex-connector-go/clients/common"
	"github.com/weex-labs/weex-connector-go/clients/contract/src/restapi"
	"github.com/weex-labs/weex-connector-go/clients/contract/src/websocketapi"
	"github.com/weex-labs/weex-connector-go/clients/contract/src/websocketstreams"
)

const (
	RESTAPIProdURL   = "https://api-contract.weex.com"
	WSAPIProdURL     = "wss://ws-contract.weex.com/v3/ws/private"
	WSStreamsProdURL = "wss://ws-contract.weex.com/v3/ws/public"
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

type WeexContractClient struct {
	RestApi          *restapi.ContractRestAPI
	WebsocketAPI     *websocketapi.ContractWebsocketAPI
	WebsocketStreams *websocketstreams.ContractWebsocketStreams
}

func defaultUserAgent() string {
	return fmt.Sprintf("weex-contract-sdk/"+VERSION+" (Go/%s; %s; %s)", runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func NewWeexContractClient(options ...ClientOption) *WeexContractClient {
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
	return &WeexContractClient{RestApi: restapi.NewContractRestAPI(restConfig), WebsocketAPI: websocketapi.NewContractWebsocketAPI(wsAPIConfig), WebsocketStreams: websocketstreams.NewContractWebsocketStreams(wsStreamsConfig)}
}

func NewWeexContractClientFromEnv(envPrefix string) *WeexContractClient {
	return NewWeexContractClient(
		WithRestAPI(common.NewConfigurationRestAPIFromEnv(envPrefix, "WEEX_BASE_URL")),
		WithWebsocketAPI(common.NewConfigurationWebSocketAPIFromEnv(envPrefix, "WEEX_WS_PRIVATE_URL")),
		WithWebsocketStreams(common.NewConfigurationWebSocketStreamsFromEnv("WEEX_WS_PUBLIC_URL")),
	)
}
