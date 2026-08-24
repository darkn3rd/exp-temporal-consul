package activities

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type consulHealthCheck struct {
	Status string `json:"Status"`
}

// WaitForConsulHealth queries the Consul HTTP health API for the given node
// and returns nil once every check on that node reports "passing". Any
// other outcome returns an error so the caller's Temporal RetryPolicy can
// poll again with backoff.
func WaitForConsulHealth(ctx context.Context, host string) error {
	url := fmt.Sprintf("http://%s:8500/v1/health/node/%s", host, host)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("building health check request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("querying Consul health API for %s: %w", host, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Consul health API for %s returned status %d", host, resp.StatusCode)
	}

	var checks []consulHealthCheck
	if err := json.NewDecoder(resp.Body).Decode(&checks); err != nil {
		return fmt.Errorf("decoding Consul health response for %s: %w", host, err)
	}

	if len(checks) == 0 {
		return fmt.Errorf("no health checks reported yet for %s", host)
	}

	for _, check := range checks {
		if check.Status != "passing" {
			return fmt.Errorf("check on %s is %s, not passing", host, check.Status)
		}
	}

	return nil
}
