package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const appPort = ":8002"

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

func processOrder(orderData *OrderData) {
	stages := []stage{
		{"validating", 1 * time.Second},
		{"processing", 2 * time.Second},
		{"confirmed", 1 * time.Second},
	}

	for _, s := range stages {
		orderData.Status = s.name
		log.Printf("Order %s - %s", orderData.OrderID, s.name)

		// TODO: Publish the status update to the message broker

		time.Sleep(s.duration)
	}

	// TODO: Add Service invocation code
	// Call pizza-kitchen: POST http://localhost:<daprPort>/cook with dapr-app-id: pizza-kitchen header
	// Call pizza-delivery: POST http://localhost:<daprPort>/deliver with dapr-app-id: pizza-delivery header
}

func createOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Received new order: %s", orderData.OrderID)
	processOrder(&orderData)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderData)
}
