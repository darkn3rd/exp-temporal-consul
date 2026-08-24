// Command starter starts a DeployHostWorkflow and sends it the manual
// intervention signal.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"go.temporal.io/sdk/client"

	"exp-temporal-consul/temporal/workflows"
)

const taskQueue = "deploy-host-task-queue"

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  starter start <host>")
	fmt.Fprintln(os.Stderr, "  starter signal <workflow-id> <retry|abort>")
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalf("unable to create Temporal client: %v", err)
	}
	defer c.Close()

	ctx := context.Background()

	switch os.Args[1] {
	case "start":
		if len(os.Args) != 3 {
			usage()
		}
		host := os.Args[2]
		workflowID := "deploy-" + host

		run, err := c.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
			ID:        workflowID,
			TaskQueue: taskQueue,
		}, workflows.DeployHostWorkflow, workflows.DeployHostParams{Host: host})
		if err != nil {
			log.Fatalf("unable to start workflow: %v", err)
		}

		fmt.Printf("started workflow %s (run %s)\n", run.GetID(), run.GetRunID())

	case "signal":
		if len(os.Args) != 4 {
			usage()
		}
		workflowID := os.Args[2]
		action := os.Args[3]

		if action != "retry" && action != "abort" {
			usage()
		}

		err := c.SignalWorkflow(ctx, workflowID, "", workflows.ManualInterventionSignalName, workflows.ManualInterventionSignal{Action: action})
		if err != nil {
			log.Fatalf("unable to signal workflow: %v", err)
		}

		fmt.Printf("sent %q signal to workflow %s\n", action, workflowID)

	default:
		usage()
	}
}
