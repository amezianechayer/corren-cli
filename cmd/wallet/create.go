package wallet

import (
	"encoding/json"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	var owner, asset string
	cmd := &cobra.Command{
		Use:   "create --owner <owner> --asset <asset>",
		Short: "Create a wallet",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Post("/wallets", map[string]string{"owner": owner, "asset": asset})
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var w wallet
			_ = json.Unmarshal(data, &w)
			internal.Success(cmd, "created wallet %s (owner %s, asset %s)", w.ID, w.Owner, w.Asset)
			return nil
		},
	}
	cmd.Flags().StringVar(&owner, "owner", "", "wallet owner (required)")
	cmd.Flags().StringVar(&asset, "asset", "", "wallet asset, e.g. AED.2 (required)")
	_ = cmd.MarkFlagRequired("owner")
	_ = cmd.MarkFlagRequired("asset")
	return cmd
}
