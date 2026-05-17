package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	dapr "github.com/dapr/go-sdk/client"
)

const (
	appPort         = ":8002"
	daprPubSubName  = "pizzapubsub"
	daprPubSubTopic = "orders"
	daprHTTPPort    = 3502
)

type Customer struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
}

type OrderData struct {
	OrderID   string   `json:"order_id"`
	PizzaType string   `json:"pizza_type"`
	Size      string   `json:"size"`
	Status    string   `json:"status,omitempty"`
	Error     string   `json:"error,omitempty"`
	Customer  Customer `json:"customer"`
}

type stage struct {
	name     string
	duration time.Duration
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /order", createOrder)

	log.Printf("Starting pizza-storefront service on port %s", appPort)
	if err := http.ListenAndServe(appPort, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func processOrder(orderData *OrderData) error {
	stages := []stage{
		{"validating", 1 * time.Second},
		{"processing", 2 * time.Second},
		{"confirmed", 1 * time.Second},
	}

	client, err := dapr.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create dapr client: %w", err)
	}
	defer client.Close()

	for _, s := range stages {
		orderData.Status = s.name
		log.Printf("Order %s - %s", orderData.OrderID, s.name)

		// Publish status update to the message broker
		if err := client.PublishEvent(
			context.Background(),
			daprPubSubName,
			daprPubSubTopic,
			orderData,
			dapr.PublishEventWithContentType("application/json"),
		); err != nil {
			return fmt.Errorf("failed to publish event: %w", err)
		}

		time.Sleep(s.duration)
	}

	// Call pizza-kitchen via Dapr service invocation
	if err := invokeService("pizza-kitchen", "cook", orderData); err != nil {
		return fmt.Errorf("failed to call pizza-kitchen: %w", err)
	}

	// Call pizza-delivery via Dapr service invocation
	if err := invokeService("pizza-delivery", "deliver", orderData); err != nil {
		return fmt.Errorf("failed to call pizza-delivery: %w", err)
	}

	return nil
}

// invokeService calls another Dapr service using the sidecar HTTP proxy
func invokeService(appID, method string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	targetURL := fmt.Sprintf("http://localhost:%d/%s", daprHTTPPort, method)
	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("dapr-app-id", appID)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	log.Printf("Service invocation to %s/%s: status %d", appID, method, resp.StatusCode)
	return nil
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Received new order: %s", orderData.OrderID)

	if err := processOrder(&orderData); err != nil {
		log.Printf("Error processing order: %v", err)
		orderData.Status = "failed"
		orderData.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderData)
}
