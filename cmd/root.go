// Package cmd implements the ood-router-adapter CLI: a content-based dispatcher
// that inspects an OOD job spec and routes it to the appropriate AWS compute
// backend's adapter binary.
package cmd

import (
	"github.com/spf13/cobra"
)

var version = "dev" // overridden at release time via -ldflags -X .../cmd.version

var (
	region      string
	policyPath  string
	adaptersDir string
)

var rootCmd = &cobra.Command{
	Version: version,
	Use:     "ood-router-adapter",
	Short:   "Route an OOD job to the best AWS compute backend by inspecting the job spec",
	Long: `ood-router-adapter is a thin dispatcher. It reads a JSON job spec, decides which
AWS backend fits (HealthOmics, Step Functions, EMR Serverless, SageMaker Training,
Fargate, or Batch) using an ordered rule set, and shells out to that backend's
adapter binary. It returns a backend-prefixed job ID (e.g. "batch:abc-123") so
status/delete can route back to the right adapter.

Routing is overridable per job (an explicit "adapter" field in the spec) and per
deployment (a --policy file). The router holds no AWS credentials of its own; the
backend adapters it calls do.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&region, "region", "us-east-1", "AWS region (passed through to the backend adapter)")
	pf.StringVar(&policyPath, "policy", "", "path to a JSON routing-policy file (default: built-in rules)")
	pf.StringVar(&adaptersDir, "adapters-dir", "/usr/local/lib/ood-adapters", "directory holding the ood-<backend>-adapter binaries")
}
