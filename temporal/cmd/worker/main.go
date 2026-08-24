package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"exp-temporal-consul/temporal/activities"
	"exp-temporal-consul/temporal/workflows"
)

// TaskQueue must match the one used by cmd/starter.
const TaskQueue = "deploy-host-task-queue"

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalf("unable to create Temporal client: %v", err)
	}
	defer c.Close()

	w := worker.New(c, TaskQueue, worker.Options{})

	w.RegisterWorkflow(workflows.DeployHostWorkflow)
	w.RegisterActivity(activities.ValidateHost)
	w.RegisterActivity(activities.RunAnsiblePlaybook)
	w.RegisterActivity(activities.WaitForConsulHealth)
	w.RegisterActivity(activities.CompensateDeployment)

	log.Println("starting worker on task queue", TaskQueue)
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalf("worker stopped: %v", err)
	}
}
