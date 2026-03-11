package main

import (
	"fmt"

	weexspot "github.com/weex-labs/weex-connector-go/clients/spot"
)

func main() {
	client := weexspot.NewWeexSpotClientFromEnv("WEEX_")
	response, err := client.RestApi.GeneralApi.Ping(nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(response.RawBody)
}
