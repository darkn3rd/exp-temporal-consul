package activities

import (
	"context"
	"fmt"
	"net"
)

// ValidateHost confirms the target host is a known, resolvable node before
// any deployment work begins. An unresolvable host is a mistake (typo,
// wrong environment) rather than a transient failure, so the workflow does
// not wrap this activity in a retry policy.
func ValidateHost(ctx context.Context, host string) (bool, error) {
	if host == "" {
		return false, fmt.Errorf("host must not be empty")
	}

	if _, err := net.DefaultResolver.LookupHost(ctx, host); err != nil {
		return false, fmt.Errorf("host %q is not resolvable: %w", host, err)
	}

	return true, nil
}
