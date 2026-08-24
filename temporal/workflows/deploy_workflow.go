package workflows

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	"exp-temporal-consul/temporal/activities"
)

// DeployHostParams are the inputs to DeployHostWorkflow.
type DeployHostParams struct {
	Host string
}

// ManualInterventionSignalName is the signal an operator sends via the
// starter CLI to unblock a workflow that is waiting after a permanent
// Ansible deployment failure.
const ManualInterventionSignalName = "manual-intervention"

// ManualInterventionSignal is the payload sent with that signal.
type ManualInterventionSignal struct {
	// Action is either "retry" (attempt the Ansible run one more time) or
	// "abort" (give up and run compensation).
	Action string
}

// DeployHostWorkflow validates a host, runs an Ansible deployment against
// it, waits for the resulting services to report healthy in Consul, retries
// transient failures automatically via Temporal's RetryPolicy, pauses for
// an operator signal when the deployment fails permanently, and
// compensates (removes the host from the Consul cluster) if the deployment
// cannot be recovered.
func DeployHostWorkflow(ctx workflow.Context, params DeployHostParams) (string, error) {
	logger := workflow.GetLogger(ctx)

	validateCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 1,
		},
	})

	var validated bool
	if err := workflow.ExecuteActivity(validateCtx, activities.ValidateHost, params.Host).Get(validateCtx, &validated); err != nil {
		return "", temporal.NewApplicationError("host validation failed", "InvalidHost", err)
	}

	deployCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:        5 * time.Second,
			BackoffCoefficient:     2.0,
			MaximumInterval:        time.Minute,
			MaximumAttempts:        3,
			NonRetryableErrorTypes: []string{activities.PermanentDeployErrorType},
		},
	})

	deployErr := workflow.ExecuteActivity(deployCtx, activities.RunAnsiblePlaybook, params.Host).Get(deployCtx, nil)

	if deployErr != nil {
		logger.Warn("Ansible deployment did not succeed, pausing for manual intervention", "host", params.Host, "error", deployErr)

		var signal ManualInterventionSignal
		workflow.GetSignalChannel(ctx, ManualInterventionSignalName).Receive(ctx, &signal)

		if signal.Action == "retry" {
			logger.Info("operator requested retry", "host", params.Host)
			deployErr = workflow.ExecuteActivity(deployCtx, activities.RunAnsiblePlaybook, params.Host).Get(deployCtx, nil)
		}

		if deployErr != nil {
			return runCompensation(ctx, params.Host, deployErr)
		}
	}

	healthCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    3 * time.Second,
			BackoffCoefficient: 1.5,
			MaximumInterval:    15 * time.Second,
			MaximumAttempts:    10,
		},
	})

	if err := workflow.ExecuteActivity(healthCtx, activities.WaitForConsulHealth, params.Host).Get(healthCtx, nil); err != nil {
		return runCompensation(ctx, params.Host, err)
	}

	return "deployed", nil
}

// runCompensation deregisters the host from Consul and surfaces the
// original failure that triggered the rollback.
func runCompensation(ctx workflow.Context, host string, cause error) (string, error) {
	compCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	})

	if compErr := workflow.ExecuteActivity(compCtx, activities.CompensateDeployment, host).Get(compCtx, nil); compErr != nil {
		return "", temporal.NewApplicationError("deployment failed and compensation also failed", "CompensationFailed", cause, compErr)
	}

	return "", temporal.NewApplicationError("deployment failed, compensation applied", "DeploymentFailed", cause)
}
