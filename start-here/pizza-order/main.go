package main

import (
	"encoding/json"
	"log"
	"net/http"
)

const appPort = ":8001"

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

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders-sub", ordersSubscription)
	mux.HandleFunc("POST /order", createOrder)
	mux.HandleFunc("GET /order/{order_id}", getOrder)
	mux.HandleFunc("DELETE /order/{order_id}", deleteOrder)

	log.Printf("Starting pizza-order service on port %s", appPort)
	if err := http.ListenAndServe(appPort, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// ordersSubscription handles order status updates received via pub/sub
func ordersSubscription(w http.ResponseWriter, r *http.Request) {
	var event map[string]any
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Extract order data from the CloudEvent
	dataBytes, err := json.Marshal(event["data"])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var orderData OrderData
	if err := json.Unmarshal(dataBytes, &orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Received order update for order %s: %s", orderData.OrderID, orderData.Status)

	// TODO: Update the order state

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// createOrder saves a new order to the state store
func createOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Save order %s", orderData.OrderID)

	// TODO: Save the order data to the state store

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// getOrder retrieves order details from the state store
func getOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")
	log.Printf("Get order %s", orderID)

	// TODO: Get the order data from the state store

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"order_id": orderID})
}

// deleteOrder removes an order from the state store
func deleteOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")
	log.Printf("Delete order %s", orderID)

	// TODO: Delete the order data from the state store

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
