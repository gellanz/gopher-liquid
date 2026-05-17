package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

var MainUrl = "https://api.hyperliquid.xyz/info"

type HyperClient struct {
	client *http.Client
	url    string
}

func NewClient(timeout time.Duration) *HyperClient {
	return &HyperClient{
		client: &http.Client{Timeout: timeout},
		url:    MainUrl,
	}
}

func (hc *HyperClient) sendRequest(body []byte) ([]byte, error) {

	req, _ := http.NewRequest("POST", hc.url, nil)
	req.Header.Set("Content-Type", "application/json")
	req.Body = io.NopCloser(bytes.NewBuffer(body))
	req.ContentLength = int64(len(body))
	resp, err := hc.client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Server Error: %d", resp.StatusCode)
	}

	return respBytes, nil
}

func main() {

	bodyBytes := []byte(`{"type": "perpDexs"}`)

	client := NewClient(10 * time.Second)

	json, err := client.sendRequest(bodyBytes)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Response in memory: \n%v", string(json))
}
