package contracts

import (
	"encoding/json"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type contract struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	State     string `json:"state"`
	CreatedAt string `json:"created_at"`
}

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List contracts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/contracts")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var cs []contract
			_ = json.Unmarshal(data, &cs)
			rows := make([][]string, 0, len(cs))
			for _, c := range cs {
				rows = append(rows, []string{c.ID, c.Type, c.State, c.CreatedAt})
			}
			internal.Table(cmd, []string{"id", "type", "state", "created_at"}, rows)
			return nil
		},
	}
}
