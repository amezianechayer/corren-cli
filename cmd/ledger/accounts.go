package ledger

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type account struct {
	Address  string           `json:"address"`
	Balances map[string]int64 `json:"balances"`
}

func newAccountsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "accounts",
		Short: "List ledger accounts and balances",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/accounts")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var cur cursor
			_ = json.Unmarshal(data, &cur)
			var accs []account
			if err := json.Unmarshal(cur.Data, &accs); err != nil || len(accs) == 0 {
				// some deployments return a bare array rather than a cursor
				_ = json.Unmarshal(data, &accs)
			}
			rows := make([][]string, 0, len(accs))
			for _, a := range accs {
				rows = append(rows, []string{a.Address, formatBalances(a.Balances)})
			}
			internal.Table(cmd, []string{"address", "balances"}, rows)
			return nil
		},
	}
}

func formatBalances(b map[string]int64) string {
	if len(b) == 0 {
		return "-"
	}
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+" "+strconv.FormatInt(b[k], 10))
	}
	return strings.Join(parts, ", ")
}
