package common

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type HeadersFactory func() (map[string]string, error)

type BaseWebSocketClient struct {
	streamURL      string
	timeout        time.Duration
	reconnectDelay time.Duration
	headersFactory HeadersFactory
	conn           *websocket.Conn
	subscriptions  map[string]struct{}
	requestID      int64
	mu             sync.Mutex
}

func NewBaseWebSocketClient(streamURL string, timeout time.Duration, reconnectDelay time.Duration, headersFactory HeadersFactory) *BaseWebSocketClient {
	return &BaseWebSocketClient{streamURL: streamURL, timeout: timeout, reconnectDelay: reconnectDelay, headersFactory: headersFactory, subscriptions: map[string]struct{}{}}
}

func (client *BaseWebSocketClient) Connect() error {
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.conn != nil {
		return nil
	}
	if client.streamURL == "" {
		return &ClientError{BaseError: BaseError{Message: "websocket stream URL is not configured"}}
	}
	headers := http.Header{}
	if client.headersFactory != nil {
		generated, err := client.headersFactory()
		if err != nil {
			return err
		}
		for key, value := range generated {
			headers.Set(key, value)
		}
	}
	dialer := websocket.Dialer{HandshakeTimeout: client.timeout}
	conn, _, err := dialer.Dial(client.streamURL, headers)
	if err != nil {
		return &NetworkError{BaseError: BaseError{Message: fmt.Sprintf("websocket connect failed: %v", err)}}
	}
	client.conn = conn
	return nil
}

func (client *BaseWebSocketClient) Reconnect() error {
	client.Close()
	time.Sleep(client.reconnectDelay)
	if err := client.Connect(); err != nil {
		return err
	}
	channels := make([]string, 0, len(client.subscriptions))
	for channel := range client.subscriptions {
		channels = append(channels, channel)
	}
	sort.Strings(channels)
	for _, channel := range channels {
		if err := client.SendJSON(map[string]any{"method": "SUBSCRIBE", "params": []string{channel}, "id": client.NextRequestID()}); err != nil {
			return err
		}
	}
	return nil
}

func (client *BaseWebSocketClient) NextRequestID() int64 {
	client.mu.Lock()
	defer client.mu.Unlock()
	client.requestID++
	return client.requestID
}

func (client *BaseWebSocketClient) SendJSON(payload map[string]any) error {
	if err := client.Connect(); err != nil {
		return err
	}
	text, err := CompactJSON(payload)
	if err != nil {
		return err
	}
	client.mu.Lock()
	conn := client.conn
	client.mu.Unlock()
	if conn == nil {
		return &ClientError{BaseError: BaseError{Message: "websocket connection is not available"}}
	}
	if err := conn.WriteMessage(websocket.TextMessage, []byte(text)); err != nil {
		if reconnectErr := client.Reconnect(); reconnectErr != nil {
			return reconnectErr
		}
		client.mu.Lock()
		conn = client.conn
		client.mu.Unlock()
		if conn == nil {
			return &ClientError{BaseError: BaseError{Message: "websocket connection is not available after reconnect"}}
		}
		return conn.WriteMessage(websocket.TextMessage, []byte(text))
	}
	return nil
}

func (client *BaseWebSocketClient) Receive() (any, error) {
	if err := client.Connect(); err != nil {
		return nil, err
	}
	client.mu.Lock()
	conn := client.conn
	client.mu.Unlock()
	if conn == nil {
		return nil, &ClientError{BaseError: BaseError{Message: "websocket connection is not available"}}
	}
	_, raw, err := conn.ReadMessage()
	if err != nil {
		if reconnectErr := client.Reconnect(); reconnectErr != nil {
			return nil, reconnectErr
		}
		client.mu.Lock()
		conn = client.conn
		client.mu.Unlock()
		if conn == nil {
			return nil, &ClientError{BaseError: BaseError{Message: "websocket connection is not available after reconnect"}}
		}
		_, raw, err = conn.ReadMessage()
		if err != nil {
			return nil, &NetworkError{BaseError: BaseError{Message: fmt.Sprintf("websocket receive failed: %v", err)}}
		}
	}
	parsed := parseResponseBody(string(raw))
	if payload, ok := parsed.(map[string]any); ok {
		if event, ok := payload["event"].(string); ok && event == "ping" && payload["time"] != nil {
			_ = client.SendJSON(map[string]any{"method": "PONG", "id": int64(1)})
		}
	}
	return parsed, nil
}

func (client *BaseWebSocketClient) SubscribeChannel(channel string) error {
	if err := client.SendJSON(map[string]any{"method": "SUBSCRIBE", "params": []string{channel}, "id": client.NextRequestID()}); err != nil {
		return err
	}
	client.subscriptions[channel] = struct{}{}
	return nil
}

func (client *BaseWebSocketClient) UnsubscribeChannel(channel string) error {
	if err := client.SendJSON(map[string]any{"method": "UNSUBSCRIBE", "params": []string{channel}, "id": client.NextRequestID()}); err != nil {
		return err
	}
	delete(client.subscriptions, channel)
	return nil
}

func (client *BaseWebSocketClient) Close() {
	client.mu.Lock()
	defer client.mu.Unlock()
	if client.conn != nil {
		_ = client.conn.Close()
		client.conn = nil
	}
}
