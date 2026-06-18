package wallet

import (
	"encoding/json"
	"net/url"
	"sort"
	"strconv"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type balances struct {
	WalletID  string           `json:"wallet_id"`
	Available map[string]int64 `json:"available"`
	Held      map[string]int64 `json:"held"`
}

func newBalanceCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "balance <wallet-id>",
		Short: "Show a wallet's available and held balances",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/wallets/" + url.PathEscape(args[0]) + "/balances")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var b balances
			_ = json.Unmarshal(data, &b)
			assets := map[string]bool{}
			for a := range b.Available {
				assets[a] = true
			}
			for a := range b.Held {
				assets[a] = true
			}
			keys := make([]string, 0, len(assets))
			for a := range assets {
				keys = append(keys, a)
			}
			sort.Strings(keys)
			rows := make([][]string, 0, len(keys))
			for _, a := range keys {
				rows = append(rows, []string{a, strconv.FormatInt(b.Available[a], 10), strconv.FormatInt(b.Held[a], 10)})
			}
			internal.Table(cmd, []string{"asset", "available", "held"}, rows)
			return nil
		},
	}
}
