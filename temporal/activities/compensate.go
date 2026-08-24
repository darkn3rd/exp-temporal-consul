package activities

import (
	"context"
	"fmt"
	"net/http"

	"go.temporal.io/sdk/activity"
)

// CompensateDeployment rolls back a failed deployment by asking the host's
// local Consul agent to leave the cluster gracefully, so the failed node
// stops appearing as a healthy member and its services drop out of
// DNS/health queries. This is the workflow's saga-style compensating
// action for a deployment that could not be recovered.
func CompensateDeployment(ctx context.Context, host string) error {
	logger := activity.GetLogger(ctx)

	url := fmt.Sprintf("http://%s:8500/v1/agent/leave", host)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, nil)
	if err != nil {
		return fmt.Errorf("building compensation request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		logger.Error("compensation request failed", "host", host, "error", err)
		return fmt.Errorf("asking %s to leave the Consul cluster: %w", host, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("compensation for %s returned status %d", host, resp.StatusCode)
	}

	logger.Info("compensation applied: host removed from Consul cluster", "host", host)
	return nil
}
