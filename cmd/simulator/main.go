package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type point struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func main() {
	baseURL := flag.String("base-url", "http://127.0.0.1", "base URL without service port")
	drivers := flag.Int("drivers", 100, "number of simulated drivers")
	passengers := flag.Int("passengers", 25, "number of simulated passengers")
	flag.Parse()

	var wg sync.WaitGroup
	for i := 0; i < *drivers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			post(fmt.Sprintf("%s:8003/drivers/online", *baseURL), map[string]any{
				"driver_id": fmt.Sprintf("driver-%d", index),
				"latitude":  41.03 + float64(index%20)/1000,
				"longitude": 28.97 + float64(index%20)/1000,
			})
		}(i)
	}

	for i := 0; i < *passengers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			post(fmt.Sprintf("%s:8002/rides", *baseURL), map[string]any{
				"passenger_id": fmt.Sprintf("passenger-%d", index),
				"pickup":       point{Latitude: 41.03, Longitude: 28.97},
				"dropoff":      point{Latitude: 41.05, Longitude: 29.00},
			})
		}(i)
	}

	wg.Wait()
	fmt.Printf("simulation complete drivers=%d passengers=%d\n", *drivers, *passengers)
}

func post(url string, body map[string]any) {
	payload, _ := json.Marshal(body)
	client := http.Client{Timeout: 5 * time.Second}
	response, err := client.Post(url, "application/json", bytes.NewReader(payload))
	if err != nil {
		fmt.Printf("request failed url=%s error=%s\n", url, err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		fmt.Printf("request failed url=%s status=%d\n", url, response.StatusCode)
	}
}
