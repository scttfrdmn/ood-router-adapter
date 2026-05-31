// Package dispatch shells out to a backend's adapter binary and encodes/decodes
// the backend-prefixed job IDs the router returns to OOD.
package dispatch

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// AdapterPath returns the binary path for a backend under adaptersDir, following
// the ecosystem naming convention ood-<backend>-adapter.
func AdapterPath(adaptersDir, backend string) string {
	return filepath.Join(adaptersDir, "ood-"+backend+"-adapter")
}

// EncodeID prefixes an inner job ID with its backend: "batch:abc-123".
func EncodeID(backend, innerID string) string {
	return backend + ":" + innerID
}

// DecodeID splits a "<backend>:<inner-id>" job ID. The inner ID may itself
// contain colons (e.g. an ARN), so only the first colon is the separator.
func DecodeID(jobID string) (backend, innerID string, err error) {
	i := strings.IndexByte(jobID, ':')
	if i <= 0 || i == len(jobID)-1 {
		return "", "", fmt.Errorf("malformed job id %q: expected <backend>:<inner-id>", jobID)
	}
	return jobID[:i], jobID[i+1:], nil
}

// Runner executes a command; swapped out in tests.
type Runner func(ctx context.Context, name string, args []string, stdin []byte) ([]byte, error)

// ExecRunner runs the command, feeds stdin (may be nil), returns stdout, and
// streams stderr through to the caller's stderr.
func ExecRunner(ctx context.Context, name string, args []string, stdin []byte) ([]byte, error) {
	c := exec.CommandContext(ctx, name, args...)
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("%s %v: %w", name, args, err)
	}
	return out.Bytes(), nil
}
