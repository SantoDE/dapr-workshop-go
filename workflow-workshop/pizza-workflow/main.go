package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

const appPort = ":8005"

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
	Customer  Customer `json:"customer"`
}

type ValidationData struct {
	OrderID  string `json:"order_id"`
	Approved bool   `json:"approved"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /start-order", startOrder)
	mux.HandleFunc("POST /validate-pizza", validatePizza)
	mux.HandleFunc("GET /get-status/{order_id}", getStatus)
	mux.HandleFunc("POST /pause-order", pauseOrder)
	mux.HandleFunc("POST /resume-order", resumeOrder)
	mux.HandleFunc("POST /cancel-order", cancelOrder)

	// TODO: Create a workflow worker
	// w, err := workflow.NewWorker()
	// if err != nil {
	//     log.Fatalf("Failed to create workflow worker: %v", err)
	// }

	// TODO: Register workflows and activities
	// w.RegisterWorkflow(PizzaOrderWorkflow)
	// w.RegisterActivity(CookPizzaActivity)
	// w.RegisterActivity(DeliverPizzaActivity)

	// TODO: Start the workflow runtime in a goroutine
	// go func() {
	//     if err := w.Start(); err != nil {
	//         log.Fatalf("Failed to start workflow worker: %v", err)
	//     }
	// }()
	// defer w.Shutdown()

	log.Printf("Starting pizza-workflow service on port %s", appPort)
	if err := http.ListenAndServe(appPort, mux); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func startOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instanceID := fmt.Sprintf("pizza-order-%s", orderData.OrderID)

	// TODO: Create a workflow client and start the workflow
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// _, err = wfClient.ScheduleNewWorkflow(r.Context(), "PizzaOrderWorkflow",
	//     workflow.WithInstanceID(instanceID),
	//     workflow.WithInput(orderData))
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"order_id":             orderData.OrderID,
		"workflow_instance_id": instanceID,
		"status":               "started",
	})
}

func validatePizza(w http.ResponseWriter, r *http.Request) {
	var validationData ValidationData
	if err := json.NewDecoder(r.Body).Decode(&validationData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instanceID := fmt.Sprintf("pizza-order-%s", validationData.OrderID)

	// TODO: Send the validation event to the running workflow
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// err = wfClient.RaiseEvent(r.Context(), instanceID, "pizza-approval", validationData.Approved)
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	_ = instanceID

	status := "rejected"
	if validationData.Approved {
		status = "approved"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"order_id":          validationData.OrderID,
		"validation_status": status,
	})
}

func getStatus(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")
	instanceID := fmt.Sprintf("pizza-order-%s", orderID)

	// TODO: Fetch the workflow status
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// metadata, err := wfClient.FetchWorkflowMetadata(r.Context(), instanceID)
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// return metadata.RuntimeStatus
	_ = instanceID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"order_id": orderID, "status": "unknown"})
}

func pauseOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instanceID := fmt.Sprintf("pizza-order-%s", orderData.OrderID)

	// TODO: Pause the workflow
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// if err := wfClient.SuspendWorkflow(r.Context(), instanceID, "paused by user"); err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	_ = instanceID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"order_id": orderData.OrderID,
		"status":   "paused",
	})
}

func resumeOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instanceID := fmt.Sprintf("pizza-order-%s", orderData.OrderID)

	// TODO: Resume the workflow
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// if err := wfClient.ResumeWorkflow(r.Context(), instanceID, "resumed by user"); err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	_ = instanceID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"order_id": orderData.OrderID,
		"status":   "resumed",
	})
}

func cancelOrder(w http.ResponseWriter, r *http.Request) {
	var orderData OrderData
	if err := json.NewDecoder(r.Body).Decode(&orderData); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instanceID := fmt.Sprintf("pizza-order-%s", orderData.OrderID)

	// TODO: Terminate the workflow
	// wfClient, err := workflow.NewClient()
	// if err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	// defer wfClient.Close()
	//
	// if err := wfClient.TerminateWorkflow(r.Context(), instanceID, "cancelled by user"); err != nil {
	//     http.Error(w, err.Error(), http.StatusInternalServerError)
	//     return
	// }
	_ = instanceID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"order_id": orderData.OrderID,
		"status":   "cancelled",
	})
}

// TODO: Implement the pizza order workflow
// func PizzaOrderWorkflow(ctx *workflow.WorkflowContext) (any, error) {
//     var input OrderData
//     if err := ctx.GetInput(&input); err != nil {
//         return nil, err
//     }
//
//     // Step 1: Cook the pizza
//     var cooked OrderData
//     if err := ctx.CallActivity(CookPizzaActivity,
//         workflow.ActivityInput(input)).Await(&cooked); err != nil {
//         return nil, err
//     }
//
//     // Step 2: Wait for human approval
//     var approved bool
//     if err := ctx.WaitForExternalEvent("pizza-approval",
//         0).Await(&approved); err != nil {
//         return nil, err
//     }
//
//     if !approved {
//         return &OrderData{OrderID: input.OrderID, Status: "rejected"}, nil
//     }
//
//     // Step 3: Deliver the pizza
//     var delivered OrderData
//     if err := ctx.CallActivity(DeliverPizzaActivity,
//         workflow.ActivityInput(cooked)).Await(&delivered); err != nil {
//         return nil, err
//     }
//
//     return &delivered, nil
// }

// TODO: Implement the cook pizza activity
// func CookPizzaActivity(ctx workflow.ActivityContext) (any, error) {
//     var input OrderData
//     if err := ctx.GetInput(&input); err != nil {
//         return nil, err
//     }
//     // Call pizza-kitchen service via service invocation
//     // ...
//     return &input, nil
// }

// TODO: Implement the deliver pizza activity
// func DeliverPizzaActivity(ctx workflow.ActivityContext) (any, error) {
//     var input OrderData
//     if err := ctx.GetInput(&input); err != nil {
//         return nil, err
//     }
//     // Call pizza-delivery service via service invocation
//     // ...
//     return &input, nil
// }
