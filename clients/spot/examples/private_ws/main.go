package main

import (
	"fmt"

	weexspot "github.com/weex-labs/weex-connector-go/clients/spot"
)

func main() {
	client := weexspot.NewWeexSpotClientFromEnv("WEEX_")
	if err := client.WebsocketAPI.Connect(); err != nil {
		panic(err)
	}
	if err := client.WebsocketAPI.SubscribeOrders(); err != nil {
		panic(err)
	}
	payload, err := client.WebsocketAPI.Receive()
	if err != nil {
		panic(err)
	}
	fmt.Println(payload)
}
