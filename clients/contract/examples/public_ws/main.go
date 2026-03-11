package main

import (
	"fmt"

	weexcontract "github.com/weex-labs/weex-connector-go/clients/contract"
)

func main() {
	client := weexcontract.NewWeexContractClientFromEnv("WEEX_")
	if err := client.WebsocketStreams.Connect(); err != nil {
		panic(err)
	}
	if err := client.WebsocketStreams.SubscribeTicker("BTCUSDT"); err != nil {
		panic(err)
	}
	payload, err := client.WebsocketStreams.Receive()
	if err != nil {
		panic(err)
	}
	fmt.Println(payload)
}
