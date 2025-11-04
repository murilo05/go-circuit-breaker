package main

import (
	"fmt"
	"go-circuit-breaker/internal"
	"net/http"
	"time"

	"github.com/sony/gobreaker"
)

func callExternalAPI() (string, error) {
	resp, err := http.Get("http://localhost:8081/unstable")
	if err != nil || resp.StatusCode >= 500 {
		return "", fmt.Errorf("failed request")
	}
	defer resp.Body.Close()
	return "OK", nil
}

func main() {
	go internal.StartMockServer() // Start External API Mock

	settings := gobreaker.Settings{
		Name:        "HTTP GET Circuit Breaker",
		MaxRequests: 1,
		Interval:    0,
		Timeout:     5 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 3
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			fmt.Printf("State changed: %v -> %v\n", from, to)
		},
	}

	cb := gobreaker.NewCircuitBreaker(settings)

	for {
		result, err := cb.Execute(func() (interface{}, error) {
			return callExternalAPI()
		})

		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("Result:", result)
		}
		time.Sleep(1 * time.Second)
	}
}
