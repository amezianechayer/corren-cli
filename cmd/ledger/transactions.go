package ledger

import (
	"encoding/json"
	"strconv"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type posting struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Asset       string `json:"asset"`
	Amount      int64  `json:"amount"`
}

type transaction struct {
	TxID      int64     `json:"txid"`
	Timestamp string    `json:"timestamp"`
	Reference string    `json:"reference"`
	Postings  []posting `json:"postings"`
}

// cursor is the paged result envelope (corren's query.Cursor).
type cursor struct {
	Data json.RawMessage `json:"data"`
}

func newTransactionsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "transactions",
		Aliases: []string{"txs"},
		Short:   "List ledger transactions",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/transactions")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var cur cursor
			_ = json.Unmarshal(data, &cur)
			var txs []transaction
			_ = json.Unmarshal(cur.Data, &txs)
			rows := make([][]string, 0, len(txs))
			for _, t := range txs {
				rows = append(rows, []string{strconv.FormatInt(t.TxID, 10), t.Timestamp, t.Reference, strconv.Itoa(len(t.Postings))})
			}
			internal.Table(cmd, []string{"txid", "timestamp", "reference", "postings"}, rows)
			return nil
		},
	}
}
