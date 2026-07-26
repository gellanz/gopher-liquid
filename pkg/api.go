package main

import (
	"bytes"
	"fmt"
	"regexp"
	"time"

	"github.com/tidwall/gjson"
)

type APIDex struct {
	client *HyperClient
}

func NewAPIDex(timeout time.Duration) *APIDex {
	return &APIDex{client: NewClient(timeout)}
}

func (api *APIDex) GetInfo(dex_name string, info ...string) (string, error) {

	bodyBytes := []byte(`{"type": "perpDexs"}`)

	json, err := api.client.sendRequest(bodyBytes)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return "", err
	}

	var query string

	if info == nil {
		query = fmt.Sprintf(`#(name=="%s")`, dex_name)
	} else {
		query = fmt.Sprintf(`#(name=="%s".%s)`, dex_name, info)
	}
	result := gjson.GetBytes(json, query)
	return result.String(), nil
}

func (api *APIDex) GetMetadata(dex_name string, ticker ...string) (string, error) {
	bodyBytes := []byte(`{"type": "meta", "dex": "$DEX_NAME$"}`)

	if dex_name == "crypto" {
		dex_name = ""
	}

	bodyBytes = bytes.ReplaceAll(bodyBytes, []byte("$DEX_NAME$"), []byte(dex_name))
	json, err := api.client.sendRequest(bodyBytes)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	if ticker == nil {

		result := gjson.GetBytes(json, `universe.#.name`)
		info := fmt.Sprintf("Available tickers to pass as second arg are %s\n", result.String())
		re := regexp.MustCompile(`[a-zA-Z]*:`)
		tickers_info := re.ReplaceAllString(info, "")
		return tickers_info, nil

	} else {
		query := fmt.Sprintf(`universe.#(name=="xyz:%s")`, ticker[0])
		fmt.Print(query)
		result := gjson.GetBytes(json, query)
		return result.String(), nil
	}
}

func main() {
	api := NewAPIDex(9 * time.Second)
	dex_info, _ := api.GetMetadata("crypto")
	fmt.Printf("Info: %s", dex_info)
}
