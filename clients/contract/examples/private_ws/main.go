package main

import (
	"fmt"

	weexcontract "github.com/weex-labs/weex-connector-go/clients/contract"
)

func main() {
	client := weexcontract.NewWeexContractClientFromEnv("WEEX_")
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
