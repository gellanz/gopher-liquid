package main

import (
	"fmt"
	"time"

	"github.com/tidwall/gjson"
)

func get_perp_dex_info(dex_name string, info ...string) (string, error) {

	liq_client := NewClient(9 * time.Second)
	bodyBytes := []byte(`{"type": "perpDexs"}`)

	json, err := liq_client.sendRequest(bodyBytes)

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

func main() {

	dex_info, _ := get_perp_dex_info("xyz")
	fmt.Printf("Info: %s", dex_info)
}
