package contracts

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type installment struct {
	Seq     int    `json:"seq"`
	DueDate string `json:"due_date"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

type contractWithSchedule struct {
	Contract contract      `json:"contract"`
	Schedule []installment `json:"schedule"`
}

func newShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Show a contract with its schedule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/contracts/" + url.PathEscape(args[0]))
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var cw contractWithSchedule
			_ = json.Unmarshal(data, &cw)
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "id:    %s\ntype:  %s\nstate: %s\n\n", cw.Contract.ID, cw.Contract.Type, cw.Contract.State)
			rows := make([][]string, 0, len(cw.Schedule))
			for _, it := range cw.Schedule {
				rows = append(rows, []string{strconv.Itoa(it.Seq), it.DueDate, strconv.FormatInt(it.Amount, 10), it.Status})
			}
			internal.Table(cmd, []string{"seq", "due_date", "amount", "status"}, rows)
			return nil
		},
	}
}
