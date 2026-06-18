package wallet

import "github.com/spf13/cobra"

// NewCommand returns the `corren wallet` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wallet",
		Short: "Manage user wallets",
	}
	cmd.AddCommand(newListCmd(), newBalanceCmd(), newCreateCmd())
	return cmd
}
