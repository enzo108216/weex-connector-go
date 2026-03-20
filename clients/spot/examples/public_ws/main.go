package main

import (
	"fmt"

	weexspot "github.com/weex-labs/weex-connector-go/clients/spot"
)

func main() {
	client := weexspot.NewWeexSpotClientFromEnv("WEEX_")
	if err := client.WebsocketStreams.Connect(); err != nil {
		panic(err)
	}
	if err := client.WebsocketStreams.SubscribeBookTicker("BTCUSDT"); err != nil {
		panic(err)
	}
	payload, err := client.WebsocketStreams.Receive()
	if err != nil {
		panic(err)
	}
	fmt.Println(payload)
}
