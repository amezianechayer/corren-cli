package ledger

import "github.com/spf13/cobra"

// NewCommand returns the `corren ledger` command group.
func NewCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ledger",
		Short: "Inspect the raw ledger (transactions, accounts)",
	}
	cmd.AddCommand(newTransactionsCmd(), newAccountsCmd())
	return cmd
}
