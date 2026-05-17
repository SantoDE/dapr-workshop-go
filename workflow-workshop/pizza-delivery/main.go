package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	dapr "github.com/dapr/go-sdk/client"
)

const (
	appPort         = ":8004"
	daprPubSubName  = "pizzapubsub"
	daprPubSubTopic = "orders"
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
	mux.HandleFunc("POST /deliver", startDelivery)

	log.Printf("Starting pizza-delivery service on port %s", appPort)
	if err := http.ListenAndServe(appPort, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func deliverPizza(orderData *OrderData) error {
	stages := []stage{
		{"finding_driver", 2 * time.Second},
		{"driver_assigned", 1 * time.Second},
		{"picked_up", 2 * time.Second},
		{"on_the_way", 5 * time.Second},
		{"arriving", 2 * time.Second},
		{"at_location", 1 * time.Second},
	}

	client, err := dapr.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create dapr client: %w", err)
	}
	defer client.Close()

	for _, s := range stages {
		orderData.Status = "delivery_" + s.name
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

	orderData.Status = "delivered"
	log.Printf("Order %s - delivery completed", orderData.OrderID)
	return nil
}

func startDelivery(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Starting delivery for order: %s", orderData.OrderID)

	if err := deliverPizza(&orderData); err != nil {
		log.Printf("Error delivering pizza: %v", err)
		orderData.Status = "delivery_failed"
		orderData.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderData)
}
