package cmd

import (
	"fmt"
	"os"

	"github.com/amezianechayer/corren-cli/cmd/contracts"
	"github.com/amezianechayer/corren-cli/cmd/ledger"
	"github.com/amezianechayer/corren-cli/cmd/sharia"
	"github.com/amezianechayer/corren-cli/cmd/wallet"
	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

// Version is overridable at build time: -ldflags "-X .../cmd.Version=x.y.z".
var Version = "0.1.0"

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "corren",
		Short:         "Corren — the programmable Islamic-finance ledger CLI",
		Long:          "corren is the official CLI for Corren: run and validate FaRl scripts, check Sharia compliance, and manage wallets, contracts and the ledger.",
		Version:       Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().StringP(internal.ProfileFlag, "p", "", "config profile to use (default: active profile, then \"sandbox\")")
	root.PersistentFlags().StringP(internal.OutputFlag, "o", "table", "output format: table | json")
	root.PersistentFlags().StringP(internal.LedgerFlag, "l", "main", "ledger to target")
	root.PersistentFlags().Bool(internal.NoColorFlag, false, "disable colored output")

	// local FaRl commands (no server needed)
	root.AddCommand(newRunCmd())
	root.AddCommand(newValidateCmd())
	root.AddCommand(newFmtCmd())
	// auth / profiles
	root.AddCommand(newLoginCmd())
	// resource command groups
	root.AddCommand(sharia.NewCommand())
	root.AddCommand(wallet.NewCommand())
	root.AddCommand(contracts.NewCommand())
	root.AddCommand(ledger.NewCommand())

	return root
}

// Execute runs the CLI.
func Execute() {
	if err := newRootCmd().Execute(); err != nil {
		if err.Error() != "" {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
		os.Exit(1)
	}
}
