# Dapr Workshop - Go

This repository contains the starting point for you to complete the challenges from Diagrid's Dapr Workshop, implemented in Go. This workshop teaches Dapr's most popular APIs applied to a pizza delivery microservices system.

When you are ready, navigate to [Diagrid's Dapr Workshop](https://github.com/diagrid-labs/dapr-workshop) and have fun!

## Prerequisites

- [Go 1.22+](https://go.dev/dl/)
- [Dapr CLI](https://docs.dapr.io/getting-started/install-dapr-cli/)
- [Docker](https://docs.docker.com/get-docker/) (for Redis via `dapr init`)

## Setup

Initialize Dapr (includes a local Redis instance):

```bash
dapr init
```

Install dependencies for each service:

```bash
# Run in each service directory
go mod tidy
```

## Workshop Structure

### start-here (Challenges 1-3)

Skeleton services with TODO placeholders for you to implement:

- **pizza-order** (port 8001) - State store CRUD operations
- **pizza-storefront** (port 8002) - Pub/sub publishing + service invocation
- **pizza-kitchen** (port 8003) - Pub/sub publishing during cooking
- **pizza-delivery** (port 8004) - Pub/sub publishing during delivery
- **pizza-workflow** (port 8005) - Workflow lifecycle management

Run all services with Dapr multi-app run (from `start-here/`):

```bash
dapr run -f dapr.yaml
```

### workflow-workshop (Challenge 4)

Challenges 1-3 are fully implemented. Your goal is to implement the Dapr Workflow in `pizza-workflow/main.go`.

Run all services with Dapr multi-app run (from `workflow-workshop/`):

```bash
dapr run -f dapr.yaml
```

## Dapr Go SDK Reference

```go
import (
    dapr "github.com/dapr/go-sdk/client"
    "github.com/dapr/go-sdk/workflow"
)

// State store
client, _ := dapr.NewClient()
client.SaveState(ctx, storeName, key, data, nil)
item, _ := client.GetState(ctx, storeName, key, nil)
client.DeleteState(ctx, storeName, key, nil)

// Pub/Sub
client.PublishEvent(ctx, pubsubName, topicName, data,
    dapr.PublishEventWithContentType("application/json"))

// Workflow client
wfClient, _ := workflow.NewClient()
wfClient.ScheduleNewWorkflow(ctx, "WorkflowName",
    workflow.WithInstanceID(id), workflow.WithInput(data))
wfClient.FetchWorkflowMetadata(ctx, instanceID)
wfClient.RaiseEvent(ctx, instanceID, "eventName", data)
wfClient.SuspendWorkflow(ctx, instanceID, "reason")
wfClient.ResumeWorkflow(ctx, instanceID, "reason")
wfClient.TerminateWorkflow(ctx, instanceID, "reason")

// Workflow worker
w, _ := workflow.NewWorker()
w.RegisterWorkflow(MyWorkflow)
w.RegisterActivity(MyActivity)
w.Start()
defer w.Shutdown()
```
