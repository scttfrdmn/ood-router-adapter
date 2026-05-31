package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/scttfrdmn/ood-router-adapter/internal/dispatch"
	"github.com/spf13/cobra"
)

// passThrough runs `ood-<backend>-adapter <sub> <inner-id> --region <region>` for
// a backend-prefixed job ID and writes the inner adapter's stdout through.
func passThrough(sub, jobID string) error {
	backend, innerID, err := dispatch.DecodeID(jobID)
	if err != nil {
		return err
	}
	bin := dispatch.AdapterPath(adaptersDir, backend)
	out, err := dispatch.ExecRunner(context.Background(), bin,
		[]string{sub, innerID, "--region", region}, nil)
	if len(out) > 0 {
		fmt.Fprint(os.Stdout, string(out))
	}
	return err
}

var statusCmd = &cobra.Command{
	Use:   "status <backend:inner-id>",
	Short: "Route status to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("status", args[0]) },
}

var deleteCmd = &cobra.Command{
	Use:   "delete <backend:inner-id>",
	Short: "Route delete to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("delete", args[0]) },
}

var infoCmd = &cobra.Command{
	Use:   "info <backend:inner-id>",
	Short: "Route info to the backend that owns the job",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return passThrough("info", args[0]) },
}

func init() {
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(infoCmd)
}
