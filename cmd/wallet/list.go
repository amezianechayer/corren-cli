package wallet

import (
	"encoding/json"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type wallet struct {
	ID        string `json:"id"`
	Owner     string `json:"owner"`
	Asset     string `json:"asset"`
	CreatedAt string `json:"created_at"`
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List wallets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/wallets")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var ws []wallet
			_ = json.Unmarshal(data, &ws)
			rows := make([][]string, 0, len(ws))
			for _, w := range ws {
				rows = append(rows, []string{w.ID, w.Owner, w.Asset, w.CreatedAt})
			}
			internal.Table(cmd, []string{"id", "owner", "asset", "created_at"}, rows)
			return nil
		},
	}
}
