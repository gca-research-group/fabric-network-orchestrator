package cli

import (
	"fmt"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/generator"
	"github.com/spf13/cobra"
)

func newCountCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "count",
		Short: "Print exact scenario counts for every mutation count without writing files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if _, err := fmt.Fprintln(out, "mutation-count\tscenarios"); err != nil {
				return err
			}
			counts := generator.ScenarioCounts()
			for k, count := range counts {
				if _, err := fmt.Fprintf(out, "%d\t%s\n", k, count); err != nil {
					return err
				}
			}
			_, err := fmt.Fprintf(out, "Values below 0 produce 0 scenarios; values above %d use the count for %d.\n", len(counts)-1, len(counts)-1)
			return err
		},
	}
}
