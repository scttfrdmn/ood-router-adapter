package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/scttfrdmn/ood-router-adapter/internal/dispatch"
	"github.com/scttfrdmn/ood-router-adapter/internal/route"
	"github.com/spf13/cobra"
)

var submitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Route a job spec to the chosen backend's submit",
	RunE: func(cmd *cobra.Command, args []string) error {
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read job spec: %w", err)
		}
		var spec map[string]any
		if err := json.Unmarshal(raw, &spec); err != nil {
			return fmt.Errorf("decode job spec: %w", err)
		}

		policy, err := route.LoadPolicy(policyPath)
		if err != nil {
			return err
		}
		backend := route.Decide(spec, policy)

		// Shell out to the chosen backend adapter's submit, passing the ORIGINAL
		// spec on stdin unchanged (the inner adapter validates its own fields).
		bin := dispatch.AdapterPath(adaptersDir, backend)
		out, err := dispatch.ExecRunner(context.Background(), bin,
			[]string{"submit", "--region", region}, raw)
		if err != nil {
			return err
		}
		innerID := strings.TrimSpace(string(out))

		fmt.Println(dispatch.EncodeID(backend, innerID))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(submitCmd)
}
