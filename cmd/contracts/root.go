package contracts

import "github.com/spf13/cobra"

// NewCommand returns the `corren contracts` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contracts",
		Short: "Inspect Sharia contracts (Murabaha, Ijarah, …)",
	}
	cmd.AddCommand(newListCmd(), newShowCmd(), newAuditCmd())
	return cmd
}
