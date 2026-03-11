package main

import (
	"fmt"

	weexcontract "github.com/weex-labs/weex-connector-go/clients/contract"
)

func main() {
	client := weexcontract.NewWeexContractClientFromEnv("WEEX_")
	response, err := client.RestApi.MarketApi.GetCapiV3MarketTime(nil)
	if err != nil {
		panic(err)
	}
	fmt.Println(response.RawBody)
}
