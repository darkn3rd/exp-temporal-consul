package activities

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
)

// AnsibleDir is where site.yml and the inventory live, relative to the
// worker process's working directory. Overridable for tests.
var AnsibleDir = filepath.Join("..", "ansible")

// PermanentDeployErrorType is the Temporal application-error type used to
// mark an Ansible failure as permanent, so the workflow's RetryPolicy stops
// retrying and moves straight to the manual-intervention signal.
const PermanentDeployErrorType = "PermanentDeployError"

// ansibleUnreachableExitCode is the exit code ansible-playbook uses when a
// host could not be reached (SSH/connection failure) - a transient
// condition worth retrying, as opposed to a playbook/task failure.
const ansibleUnreachableExitCode = 4

// RunAnsiblePlaybook runs site.yml scoped to a single host via `-l <host>`.
// A host-unreachable exit is reported as a plain (retryable) error so the
// caller's Temporal RetryPolicy applies; any other failure is reported as a
// non-retryable PermanentDeployError so the workflow moves straight to
// manual intervention instead of burning through retries pointlessly.
func RunAnsiblePlaybook(ctx context.Context, host string) error {
	logger := activity.GetLogger(ctx)

	cmd := exec.CommandContext(ctx, "ansible-playbook", "site.yml", "-l", host)
	cmd.Dir = AnsibleDir
	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	logger.Info("ansible-playbook finished", "host", host, "output", string(output))

	if err == nil {
		return nil
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return fmt.Errorf("failed to run ansible-playbook: %w", err)
	}

	if exitErr.ExitCode() == ansibleUnreachableExitCode {
		return fmt.Errorf("host %s unreachable: %w", host, err)
	}

	return temporal.NewNonRetryableApplicationError(
		fmt.Sprintf("ansible-playbook failed permanently for host %s", host),
		PermanentDeployErrorType,
		err,
	)
}
