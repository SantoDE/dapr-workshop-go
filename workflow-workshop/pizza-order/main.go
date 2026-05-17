package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	dapr "github.com/dapr/go-sdk/client"
)

const (
	appPort         = ":8001"
	daprStoreName   = "pizzastatestore"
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

	// Extract order data from the CloudEvent data field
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

	client, err := dapr.NewClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	ctx := context.Background()
	stateKey := fmt.Sprintf("order_%s", orderData.OrderID)

	// Get existing order state and merge with the update
	existingOrder := OrderData{}
	state, err := client.GetState(ctx, daprStoreName, stateKey, nil)
	if err == nil && len(state.Value) > 0 {
		if jsonErr := json.Unmarshal(state.Value, &existingOrder); jsonErr != nil {
			log.Printf("Warning: could not parse existing state: %v", jsonErr)
		}
	}

	// Update the status while preserving other fields
	if existingOrder.OrderID == "" {
		existingOrder = orderData
	} else {
		existingOrder.Status = orderData.Status
	}

	updatedJSON, err := json.Marshal(existingOrder)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err := client.SaveState(ctx, daprStoreName, stateKey, updatedJSON, nil); err != nil {
		log.Printf("Error saving state: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Updated state for order %s", orderData.OrderID)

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

	client, err := dapr.NewClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	orderJSON, err := json.Marshal(orderData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	stateKey := fmt.Sprintf("order_%s", orderData.OrderID)
	if err := client.SaveState(context.Background(), daprStoreName, stateKey, orderJSON, nil); err != nil {
		log.Printf("Error creating order %s: %v", orderData.OrderID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("Created order %s", orderData.OrderID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// getOrder retrieves order details from the state store
func getOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")

	client, err := dapr.NewClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	stateKey := fmt.Sprintf("order_%s", orderID)
	state, err := client.GetState(context.Background(), daprStoreName, stateKey, nil)
	if err != nil {
		log.Printf("Error getting order %s: %v", orderID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if len(state.Value) == 0 {
		http.Error(w, `{"error":"Order not found"}`, http.StatusNotFound)
		return
	}

	var orderData OrderData
	if err := json.Unmarshal(state.Value, &orderData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderData)
}

// deleteOrder removes an order from the state store
func deleteOrder(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")

	client, err := dapr.NewClient()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer client.Close()

	stateKey := fmt.Sprintf("order_%s", orderID)
	if err := client.DeleteState(context.Background(), daprStoreName, stateKey, nil); err != nil {
		log.Printf("Error deleting order %s: %v", orderID, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
