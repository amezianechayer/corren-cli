package sharia

import "github.com/spf13/cobra"

// NewCommand returns the `corren sharia` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sharia",
		Short: "Sharia-compliance tools for FaRl scripts",
	}
	cmd.AddCommand(newCheckCmd())
	return cmd
}
