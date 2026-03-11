package common

import (
	"net/http"
	"os"
	"strings"
	"time"
)

func normalizeEnvPrefix(prefix string) string {
	if strings.TrimSpace(prefix) == "" {
		return "WEEX_"
	}
	if strings.HasSuffix(prefix, "_") {
		return prefix
	}
	return prefix + "_"
}

type ConfigurationRestAPI struct {
	BasePath    string
	APIKey      string
	APISecret   string
	Passphrase  string
	Timeout     time.Duration
	MaxRetries  int
	BaseHeaders map[string]string
	UserAgent   string
	HTTPClient  *http.Client
}

type ConfigurationWebSocketAPI struct {
	StreamURL      string
	APIKey         string
	APISecret      string
	Passphrase     string
	Timeout        time.Duration
	ReconnectDelay time.Duration
	UserAgent      string
}

type ConfigurationWebSocketStreams struct {
	StreamURL      string
	Timeout        time.Duration
	ReconnectDelay time.Duration
	UserAgent      string
}

func NewConfigurationRestAPI() *ConfigurationRestAPI {
	return &ConfigurationRestAPI{Timeout: 30 * time.Second, MaxRetries: 0, BaseHeaders: map[string]string{}}
}

func NewConfigurationRestAPIFromEnv(envPrefix string, baseURLEnv string) *ConfigurationRestAPI {
	prefix := normalizeEnvPrefix(envPrefix)
	config := NewConfigurationRestAPI()
	config.BasePath = strings.TrimSpace(os.Getenv(baseURLEnv))
	config.APIKey = strings.TrimSpace(os.Getenv(prefix + "API_KEY"))
	config.APISecret = strings.TrimSpace(os.Getenv(prefix + "API_SECRET"))
	config.Passphrase = strings.TrimSpace(os.Getenv(prefix + "API_PASSPHRASE"))
	return config
}

func NewConfigurationWebSocketAPI() *ConfigurationWebSocketAPI {
	return &ConfigurationWebSocketAPI{Timeout: 30 * time.Second, ReconnectDelay: 1500 * time.Millisecond}
}

func NewConfigurationWebSocketAPIFromEnv(envPrefix string, streamURLEnv string) *ConfigurationWebSocketAPI {
	prefix := normalizeEnvPrefix(envPrefix)
	config := NewConfigurationWebSocketAPI()
	config.StreamURL = strings.TrimSpace(os.Getenv(streamURLEnv))
	config.APIKey = strings.TrimSpace(os.Getenv(prefix + "API_KEY"))
	config.APISecret = strings.TrimSpace(os.Getenv(prefix + "API_SECRET"))
	config.Passphrase = strings.TrimSpace(os.Getenv(prefix + "API_PASSPHRASE"))
	return config
}

func NewConfigurationWebSocketStreams() *ConfigurationWebSocketStreams {
	return &ConfigurationWebSocketStreams{Timeout: 30 * time.Second, ReconnectDelay: 1500 * time.Millisecond}
}

func NewConfigurationWebSocketStreamsFromEnv(streamURLEnv string) *ConfigurationWebSocketStreams {
	config := NewConfigurationWebSocketStreams()
	config.StreamURL = strings.TrimSpace(os.Getenv(streamURLEnv))
	return config
}
