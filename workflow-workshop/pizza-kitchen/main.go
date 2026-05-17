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
	appPort         = ":8003"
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
	mux.HandleFunc("POST /cook", startCooking)

	log.Printf("Starting pizza-kitchen service on port %s", appPort)
	if err := http.ListenAndServe(appPort, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func cookPizza(orderData *OrderData) error {
	stages := []stage{
		{"preparing_ingredients", 2 * time.Second},
		{"making_dough", 3 * time.Second},
		{"adding_toppings", 2 * time.Second},
		{"baking", 5 * time.Second},
		{"quality_check", 1 * time.Second},
	}

	client, err := dapr.NewClient()
	if err != nil {
		return fmt.Errorf("failed to create dapr client: %w", err)
	}
	defer client.Close()

	for _, s := range stages {
		orderData.Status = "cooking_" + s.name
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

	orderData.Status = "cooked"
	log.Printf("Order %s - cooking completed", orderData.OrderID)
	return nil
}

func startCooking(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Starting cooking for order: %s", orderData.OrderID)

	if err := cookPizza(&orderData); err != nil {
		log.Printf("Error cooking pizza: %v", err)
		orderData.Status = "cooking_failed"
		orderData.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderData)
}
